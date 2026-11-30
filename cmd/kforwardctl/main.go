// Package main is the entry point of the kforwardctl CLI.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/alecthomas/kong"

	"github.com/jokibln/kforwardctl/configs"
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
	LogLevel string           `kong:"name='log-level',env='KFORWARDCTL_LOG_LEVEL',default='info',enum='debug,info,warn,error',help='Verbosity: debug (also shows raw kubectl output), info, warn or error.'"`
	LogJSON  bool             `kong:"name='log-json',env='KFORWARDCTL_LOG_JSON',default='false',help='Emit one structured JSON log object per line instead of colored status lines (useful under a process manager). Colors are disabled automatically when stderr is not a terminal or NO_COLOR is set.'"`
	Version  kong.VersionFlag `kong:"name='version',help='Print version information and exit.'"`

	Up     UpCmd     `kong:"cmd,help='Start and supervise all configured port forwards.'"`
	Config ConfigCmd `kong:"cmd,help='Work with the configuration file.'"`
}

const rootDescription = `kforwardctl supervises multiple "kubectl port-forward" processes at once.

It restarts a forward with exponential back-off when kubectl exits or the local port stops accepting connections, and prints one compact status line per event instead of raw kubectl output.

Requires kubectl in your PATH, configured with access to the target cluster(s).

Quick start:
  kforwardctl config example > ~/.config/kforwardctl/config.yaml
  $EDITOR ~/.config/kforwardctl/config.yaml
  kforwardctl up

More information: https://github.com/jokibln/kforwardctl`

const upHelp = `Reads the configuration file, starts one kubectl port-forward per entry under "forwards" and keeps them running until you press Ctrl+C or send SIGTERM.

The config file is looked up in this order:
  1. --config / $KFORWARDCTL_CONFIG
  2. ./.kforwardctl.yaml
  3. $XDG_CONFIG_HOME/kforwardctl/config.yaml (default: ~/.config/kforwardctl/config.yaml)

Examples:
  kforwardctl up
  kforwardctl up --config ./staging.yaml
  kforwardctl --log-level debug up
  kforwardctl --log-json up`

// ConfigCmd groups configuration helpers.
type ConfigCmd struct {
	Example ConfigExampleCmd `kong:"cmd,help='Print an annotated example configuration to stdout.'"`
}

const configExampleHelp = `Examples:
  kforwardctl config example
  mkdir -p ~/.config/kforwardctl && kforwardctl config example > ~/.config/kforwardctl/config.yaml`

// ConfigExampleCmd prints the embedded example configuration.
type ConfigExampleCmd struct{}

// Help implements kong.HelpProvider and renders the detailed help text.
func (ConfigExampleCmd) Help() string { return configExampleHelp }

// Run writes the example configuration to stdout.
func (ConfigExampleCmd) Run() error {
	return writeExample(os.Stdout)
}

func writeExample(w io.Writer) error {
	if _, err := w.Write(configs.Example); err != nil {
		return fmt.Errorf("write example config: %w", err)
	}
	return nil
}

// Help implements kong.HelpProvider and renders the detailed help text.
func (UpCmd) Help() string { return upHelp }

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
	kctx := kong.Parse(&cli, kongOptions()...)

	reporter := buildReporter(cli.LogLevel, cli.LogJSON)
	kctx.BindTo(reporter, (*ui.Reporter)(nil))

	if err := kctx.Run(); err != nil {
		reporter.Error("command failed", err)
		os.Exit(1)
	}
}

func kongOptions() []kong.Option {
	return []kong.Option{
		kong.Name("kforwardctl"),
		kong.Description(rootDescription),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{Compact: true}),
		kong.Vars{
			"version": versionString(),
		},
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
