// Package process manages the lifecycle of a single `kubectl port-forward`
// child process.
package process

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/jokibln/kforwardctl/internal/config"
	"github.com/jokibln/kforwardctl/internal/ui"
)

// PortForward represents a running kubectl port-forward child process.
type PortForward struct {
	cmd      *exec.Cmd
	done     chan error
	exited   chan struct{}
	stopOnce sync.Once
	reporter ui.ForwardReporter
}

// EnsureKubectl verifies that the kubectl binary can be found on the PATH.
func EnsureKubectl() error {
	return ensureKubectl(exec.LookPath)
}

func ensureKubectl(lookPath func(string) (string, error)) error {
	if _, err := lookPath("kubectl"); err != nil {
		return fmt.Errorf("kubectl not found in PATH (see https://kubernetes.io/docs/tasks/tools/ for installation): %w", err)
	}
	return nil
}

// Start launches `kubectl port-forward` for the given forward configuration.
// The returned PortForward must be stopped via Stop to avoid leaking processes.
func Start(ctx context.Context, globalKubeContext string, f config.Forward, reporter ui.ForwardReporter) (*PortForward, error) {
	args := []string{}
	contextName := f.EffectiveKubeContext(globalKubeContext)
	if contextName != "" {
		args = append(args, "--context", contextName)
	}

	args = append(args,
		"-n", f.Namespace,
		"port-forward",
		"--address", f.LocalAddress,
		f.Resource,
		fmt.Sprintf("%d:%d", f.LocalPort, f.Port),
	)

	cmd := exec.CommandContext(ctx, "kubectl", args...) //nolint:gosec // args are built entirely from the local YAML config, not external/untrusted input.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("stderr pipe: %w", err)
	}

	pf := &PortForward{
		cmd:      cmd,
		done:     make(chan error, 1),
		exited:   make(chan struct{}),
		reporter: reporter,
	}

	reporter.KubectlCommand(shellJoin(args))

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start kubectl: %w", err)
	}

	go logPipe(reporter, "stdout", stdout)
	go logPipe(reporter, "stderr", stderr)

	go func() {
		pf.done <- cmd.Wait()
		close(pf.done)
		close(pf.exited)
	}()

	return pf, nil
}

// Done returns a channel that receives the kubectl exit error (or nil) once
// the process terminates. The channel is closed afterwards.
func (p *PortForward) Done() <-chan error {
	return p.done
}

// Stop terminates the kubectl process, first via SIGTERM (with a 2-second
// grace period), then SIGKILL. It is safe to call Stop multiple times.
func (p *PortForward) Stop() {
	p.stopOnce.Do(func() {
		if p.cmd == nil || p.cmd.Process == nil {
			return
		}

		pid := p.cmd.Process.Pid
		pgid, err := syscall.Getpgid(pid)
		if err == nil {
			_ = syscall.Kill(-pgid, syscall.SIGTERM)
		} else {
			_ = p.cmd.Process.Signal(syscall.SIGTERM)
		}

		select {
		case <-p.exited:
			return
		case <-time.After(2 * time.Second):
		}

		if err == nil {
			_ = syscall.Kill(-pgid, syscall.SIGKILL)
		} else {
			_ = p.cmd.Process.Kill()
		}
	})
}

func logPipe(reporter ui.ForwardReporter, streamName string, r io.Reader) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		if shouldSuppressKubectlLine(scanner.Text()) {
			continue
		}
		reporter.KubectlOutput(streamName, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		reporter.PipeError(streamName, err)
	}
}

func shellJoin(args []string) string {
	out := ""
	for i, arg := range args {
		if i > 0 {
			out += " "
		}
		out += strconv.Quote(arg)
	}
	return out
}

func shouldSuppressKubectlLine(line string) bool {
	line = strings.TrimSpace(line)
	if line == "" {
		return true
	}
	if strings.HasPrefix(line, "Handling connection for ") {
		return true
	}
	return false
}
