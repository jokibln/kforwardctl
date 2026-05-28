package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type PortForwardProcess struct {
	cmd      *exec.Cmd
	done     chan error
	stopOnce sync.Once
	logger   *log.Logger
}

func StartPortForward(ctx context.Context, globalKubeContext string, f Forward, logger *log.Logger) (*PortForwardProcess, error) {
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
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}

	pf := &PortForwardProcess{
		cmd:    cmd,
		done:   make(chan error, 1),
		logger: logger,
	}

	logger.Printf("running: kubectl %s", shellJoin(args))

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	go logPipe(logger, "stdout", stdout)
	go logPipe(logger, "stderr", stderr)

	go func() {
		pf.done <- cmd.Wait()
		close(pf.done)
	}()

	return pf, nil
}

func (p *PortForwardProcess) Done() <-chan error {
	return p.done
}

func (p *PortForwardProcess) Stop() {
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

func logPipe(logger *log.Logger, streamName string, r io.Reader) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		if shouldSuppressKubectlLine(scanner.Text()) {
			continue
		}
		logger.Printf("%s: %s", streamName, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		logger.Printf("%s read error: %v", streamName, err)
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
