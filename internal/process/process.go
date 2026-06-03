// Package process manages the lifecycle of a single `kubectl port-forward`
// child process.
package process

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/jokibln/kpf/internal/config"
)

// PortForward represents a running kubectl port-forward child process.
type PortForward struct {
	cmd      *exec.Cmd
	done     chan error
	stopOnce sync.Once
	logger   *slog.Logger
}

// Start launches `kubectl port-forward` for the given forward configuration.
// The returned PortForward must be stopped via Stop to avoid leaking processes.
func Start(ctx context.Context, globalKubeContext string, f config.Forward, logger *slog.Logger) (*PortForward, error) {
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

	cmd := exec.CommandContext(ctx, "kubectl", args...)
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
		cmd:    cmd,
		done:   make(chan error, 1),
		logger: logger,
	}

	logger.Info("running kubectl", slog.String("args", shellJoin(args)))

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start kubectl: %w", err)
	}

	go logPipe(logger, "stdout", stdout)
	go logPipe(logger, "stderr", stderr)

	go func() {
		pf.done <- cmd.Wait()
		close(pf.done)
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
		case <-p.done:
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

func logPipe(logger *slog.Logger, streamName string, r io.Reader) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		if shouldSuppressKubectlLine(scanner.Text()) {
			continue
		}
		logger.Info("kubectl output",
			slog.String("stream", streamName),
			slog.String("line", scanner.Text()),
		)
	}
	if err := scanner.Err(); err != nil {
		logger.Warn("pipe read error",
			slog.String("stream", streamName),
			slog.Any("error", err),
		)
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
