// Package supervisor runs and restarts kubectl port-forward processes for
// every entry in the configuration. It implements an exponential back-off on
// restarts and a TCP health check against the local port.
package supervisor

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jokibln/kforwardctl/internal/config"
	"github.com/jokibln/kforwardctl/internal/health"
	"github.com/jokibln/kforwardctl/internal/process"
	"github.com/jokibln/kforwardctl/internal/ui"
)

// Supervisor orchestrates all configured port forwards.
type Supervisor struct {
	cfg      config.File
	reporter ui.Reporter
}

// New constructs a Supervisor.
func New(cfg config.File, reporter ui.Reporter) *Supervisor {
	return &Supervisor{cfg: cfg, reporter: reporter}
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
	s.reporter.ShuttingDown()
	wg.Wait()
	return ctx.Err()
}

func (s *Supervisor) superviseForward(ctx context.Context, f config.Forward) {
	fr := s.reporter.ForForward(f.Name)

	backoff := s.cfg.InitialDelay()
	maxBackoff := s.cfg.MaxDelay()

	for {
		if ctx.Err() != nil {
			return
		}

		pf, err := process.Start(ctx, s.cfg.KubeContext, f, fr)
		if err != nil {
			fr.StartFailed(err)
			if !sleepOrDone(ctx, backoff) {
				return
			}
			backoff = nextBackoff(backoff, maxBackoff)
			continue
		}

		fr.Started(
			fmt.Sprintf("%s:%d", f.LocalAddress, f.LocalPort),
			fmt.Sprintf("%s:%d", f.Resource, f.Port),
		)

		startedAt := time.Now()
		reason := s.monitorForward(ctx, f, pf, fr)
		pf.Stop()

		if ctx.Err() != nil {
			fr.Stopped()
			return
		}

		if time.Since(startedAt) >= maxBackoff {
			backoff = s.cfg.InitialDelay()
		}

		fr.Restarting(reason, backoff)
		if !sleepOrDone(ctx, backoff) {
			return
		}
		backoff = nextBackoff(backoff, maxBackoff)
	}
}

func (s *Supervisor) monitorForward(ctx context.Context, f config.Forward, pf *process.PortForward, fr ui.ForwardReporter) string {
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
					fr.HealthCheckRecovered()
				}
				unhealthyCount = 0
				continue
			}

			unhealthyCount++
			fr.HealthCheckFailed(unhealthyCount, s.cfg.Restart.UnhealthyThreshold)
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
