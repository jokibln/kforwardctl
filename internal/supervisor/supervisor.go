// Package supervisor runs and restarts kubectl port-forward processes for
// every entry in the configuration. It implements an exponential back-off on
// restarts and a TCP health check against the local port.
package supervisor

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jokibln/kpf/internal/config"
	"github.com/jokibln/kpf/internal/health"
	"github.com/jokibln/kpf/internal/process"
)

// Supervisor orchestrates all configured port forwards.
type Supervisor struct {
	cfg    config.File
	logger *slog.Logger
}

// New constructs a Supervisor.
func New(cfg config.File, logger *slog.Logger) *Supervisor {
	return &Supervisor{cfg: cfg, logger: logger}
}

// Run starts one goroutine per configured forward and blocks until ctx is
// cancelled. It returns ctx.Err() on shutdown.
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
	s.logger.Info("shutdown requested, stopping port forwards")
	wg.Wait()
	return ctx.Err()
}

func (s *Supervisor) superviseForward(ctx context.Context, f config.Forward) {
	logger := s.logger.With(slog.String("forward", f.Name))

	backoff := s.cfg.InitialDelay()
	maxBackoff := s.cfg.MaxDelay()

	for {
		if ctx.Err() != nil {
			return
		}

		pf, err := process.Start(ctx, s.cfg.KubeContext, f, logger)
		if err != nil {
			logger.Error("failed to start kubectl", slog.Any("error", err))
			if !sleepOrDone(ctx, backoff) {
				return
			}
			backoff = nextBackoff(backoff, maxBackoff)
			continue
		}

		logger.Info("started",
			slog.String("local", fmt.Sprintf("%s:%d", f.LocalAddress, f.LocalPort)),
			slog.String("remote", fmt.Sprintf("%s:%d", f.Resource, f.Port)),
		)

		reason := s.monitorForward(ctx, f, pf, logger)
		pf.Stop()

		if ctx.Err() != nil {
			logger.Info("stopped")
			return
		}

		logger.Warn("restart required", slog.String("reason", reason))
		if !sleepOrDone(ctx, backoff) {
			return
		}
		backoff = nextBackoff(backoff, maxBackoff)
	}
}

func (s *Supervisor) monitorForward(ctx context.Context, f config.Forward, pf *process.PortForward, logger *slog.Logger) string {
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
			ok := health.CheckTCPPort(f.LocalAddress, f.LocalPort, 1500*time.Millisecond)
			if ok {
				if unhealthyCount > 0 {
					logger.Info("health check recovered")
				}
				unhealthyCount = 0
				continue
			}

			unhealthyCount++
			logger.Warn("health check failed",
				slog.Int("count", unhealthyCount),
				slog.Int("threshold", s.cfg.Restart.UnhealthyThreshold),
			)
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
