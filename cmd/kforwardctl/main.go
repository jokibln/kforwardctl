// Package main is the entry point of the kforwardctl CLI.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/alecthomas/kong"

	"github.com/jokibln/kforwardctl/internal/config"
	"github.com/jokibln/kforwardctl/internal/process"
	"github.com/jokibln/kforwardctl/internal/supervisor"
	"github.com/jokibln/kforwardctl/internal/ui"
)

// Version, commit and date are set at build time via -ldflags, e.g.:
//
//	go build -ldflags "-X main.version=v0.1.0 -X main.commit=$(git rev-parse --short HEAD) -X main.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
//
// They default to "dev"/"none"/"unknown" for local (non-release) builds.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

// CLI is the top-level kong command structure.
type CLI struct {
	LogLevel string           `kong:"name='log-level',env='KFORWARDCTL_LOG_LEVEL',default='info',enum='debug,info,warn,error',help='Verbosity of the CLI output.'"`
	LogJSON  bool             `kong:"name='log-json',env='KFORWARDCTL_LOG_JSON',default='false',help='Emit structured JSON logs instead of human-readable output.'"`
	Version  kong.VersionFlag `kong:"name='version',help='Print version information and exit.'"`

	Up UpCmd `kong:"cmd,help='Start and supervise all configured port forwards.'"`
}

// UpCmd starts the supervisor.
type UpCmd struct {
	Config        string `kong:"name='config',short='c',env='KFORWARDCTL_CONFIG',help='Path to YAML config file. Default: ./.kforwardctl.yaml, then $XDG_CONFIG_HOME/kforwardctl/config.yaml (~/.config/kforwardctl/config.yaml).'"`
	XDGConfigHome string `kong:"name='xdg-config-home',env='XDG_CONFIG_HOME',hidden"`
}

// Run executes the "up" command.
func (u *UpCmd) Run(reporter ui.Reporter) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = ""
	}
	path, err := config.Resolve(u.Config, config.SearchPaths(u.XDGConfigHome, homeDir))
	if err != nil {
		return err
	}

	cfg, err := config.Load(path)
	if err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	if err := process.EnsureKubectl(); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	reporter.Startup(len(cfg.Forwards))

	sup := supervisor.New(cfg, reporter)
	if err := sup.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}

	reporter.Stopped()
	return nil
}

func main() {
	var cli CLI
	kctx := kong.Parse(&cli,
		kong.Name("kforwardctl"),
		kong.Description("kforwardctl - Kubernetes port-forward supervisor"),
		kong.UsageOnError(),
		kong.Vars{"version": versionString()},
	)

	reporter := buildReporter(cli.LogLevel, cli.LogJSON)
	kctx.BindTo(reporter, (*ui.Reporter)(nil))

	if err := kctx.Run(); err != nil {
		reporter.Error("command failed", err)
		os.Exit(1)
	}
}

// buildReporter constructs the ui.Reporter used for all CLI output. In
// human mode (the default) it renders compact, colored status lines meant
// for interactive terminal use. With --log-json it falls back to fully
// structured JSON logging suited for automation and log aggregation.
func buildReporter(level string, asJSON bool) ui.Reporter {
	if asJSON {
		return ui.NewSlogReporter(buildLogger(level))
	}
	return ui.NewHumanReporter(os.Stderr, ui.ParseLevel(level))
}

// versionString formats the build-time version, commit and date into a
// single human-readable string used by the --version flag.
func versionString() string {
	return fmt.Sprintf("%s (commit %s, built %s)", version, commit, date)
}

func buildLogger(level string) *slog.Logger {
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
	handler := slog.NewJSONHandler(os.Stderr, opts)
	return slog.New(handler)
}
