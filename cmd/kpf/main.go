// Package main is the entry point of the kpf CLI.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/alecthomas/kong"

	"github.com/jokibln/kpf/internal/config"
	"github.com/jokibln/kpf/internal/supervisor"
)

// CLI is the top-level kong command structure.
type CLI struct {
	LogLevel string `kong:"name='log-level',env='KPF_LOG_LEVEL',default='info',enum='debug,info,warn,error',help='Logging level.'"`
	LogJSON  bool   `kong:"name='log-json',env='KPF_LOG_JSON',default='false',help='Emit logs as JSON.'"`

	Up UpCmd `kong:"cmd,help='Start and supervise all configured port forwards.'"`
}

// UpCmd starts the supervisor.
type UpCmd struct {
	Config string `kong:"name='config',short='c',env='KPF_CONFIG',default='.kpf.yaml',help='Path to YAML config file.'"`
}

// Run executes the "up" command.
func (u *UpCmd) Run(logger *slog.Logger) error {
	cfg, err := config.Load(u.Config)
	if err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Info("starting", slog.Int("forwards", len(cfg.Forwards)))

	sup := supervisor.New(cfg, logger)
	if err := sup.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}

	logger.Info("stopped")
	return nil
}

func main() {
	var cli CLI
	kctx := kong.Parse(&cli,
		kong.Name("kpf"),
		kong.Description("kpf - Kubernetes port-forward supervisor"),
		kong.UsageOnError(),
	)

	logger := buildLogger(cli.LogLevel, cli.LogJSON)

	if err := kctx.Run(logger); err != nil {
		logger.Error("command failed", slog.Any("error", err))
		os.Exit(1)
	}
}

func buildLogger(level string, asJSON bool) *slog.Logger {
	var lvl slog.Level
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: lvl}

	var handler slog.Handler
	if asJSON {
		handler = slog.NewJSONHandler(os.Stderr, opts)
	} else {
		handler = slog.NewTextHandler(os.Stderr, opts)
	}
	return slog.New(handler)
}
