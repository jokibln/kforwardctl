package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

type Supervisor struct {
	cfg Config
}

func NewSupervisor(cfg Config) *Supervisor {
	return &Supervisor{cfg: cfg}
}

func (s *Supervisor) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup
	for _, f := range s.cfg.Forwards {
		forward := f
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.superviseForward(ctx, forward)
		}()
	}

	<-ctx.Done()
	log.Printf("shutdown requested, stopping port forwards")
	wg.Wait()
	return ctx.Err()
}

func (s *Supervisor) superviseForward(ctx context.Context, f Forward) {
	logger := log.New(log.Writer(), fmt.Sprintf("[%s] ", f.Name), log.LstdFlags|log.Lmicroseconds)

	backoff := s.cfg.InitialDelay()
	maxBackoff := s.cfg.MaxDelay()

	for {
		if ctx.Err() != nil {
			return
		}

		pf, err := StartPortForward(ctx, s.cfg.KubeContext, f, logger)
		if err != nil {
			logger.Printf("failed to start kubectl: %v", err)
			if !sleepOrDone(ctx, backoff) {
				return
			}
			backoff = nextBackoff(backoff, maxBackoff)
			continue
		}

		logger.Printf("started: %s:%d -> %s:%d", f.LocalAddress, f.LocalPort, f.Resource, f.Port)

		reason := s.monitorForward(ctx, f, pf, logger)
		pf.Stop()

		if ctx.Err() != nil {
			logger.Printf("stopped")
			return
		}

		logger.Printf("restart required: %s", reason)
		if !sleepOrDone(ctx, backoff) {
			return
		}
		backoff = nextBackoff(backoff, maxBackoff)
	}
}

func (s *Supervisor) monitorForward(ctx context.Context, f Forward, pf *PortForwardProcess, logger *log.Logger) string {
	ticker := time.NewTicker(s.cfg.HealthCheckInterval())
	defer ticker.Stop()

	unhealthyCount := 0

	for {
		select {
		case <-ctx.Done():
			return "shutdown"
		case err := <-pf.Done():
			if err != nil {
				return fmt.Sprintf("kubectl exited: %v", err)
			}
			return "kubectl exited"
		case <-ticker.C:
			ok := CheckTCPPort(f.LocalAddress, f.LocalPort, 1500*time.Millisecond)
			if ok {
				if unhealthyCount > 0 {
					logger.Printf("health check recovered")
				}
				unhealthyCount = 0
				continue
			}

			unhealthyCount++
			logger.Printf("health check failed (%d/%d)", unhealthyCount, s.cfg.Restart.UnhealthyThreshold)
			if unhealthyCount >= s.cfg.Restart.UnhealthyThreshold {
				return "local port became unhealthy"
			}
		}
	}
}

func nextBackoff(current, max time.Duration) time.Duration {
	next := current * 2
	if next > max {
		return max
	}
	return next
}

func sleepOrDone(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
