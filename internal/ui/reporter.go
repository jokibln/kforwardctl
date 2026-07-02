// Package ui renders human-friendly, end-user facing status output for the
// kforwardctl CLI. It replaces raw structured logging for interactive use
// while still allowing a fully structured (JSON) mode for automation via
// SlogReporter.
package ui

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"
	"time"
)

// Level controls which status messages a Reporter emits.
type Level int

// Reporting levels, ordered from most to least verbose.
const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// ParseLevel converts a textual level (as accepted by the --log-level flag)
// into a Level. Unknown values default to LevelInfo.
func ParseLevel(s string) Level {
	switch s {
	case "debug":
		return LevelDebug
	case "warn":
		return LevelWarn
	case "error":
		return LevelError
	default:
		return LevelInfo
	}
}

// Reporter renders top-level status updates about the supervisor.
type Reporter interface {
	// Startup announces that the supervisor is starting the given number of
	// port forwards.
	Startup(count int)
	// ShuttingDown announces that a shutdown was requested.
	ShuttingDown()
	// Stopped announces that the supervisor has finished shutting down.
	Stopped()
	// Error reports an unrecoverable error.
	Error(msg string, err error)
	// ForForward returns a reporter scoped to a single named forward.
	ForForward(name string) ForwardReporter
}

// ForwardReporter renders status updates for a single supervised port
// forward.
type ForwardReporter interface {
	Started(local, remote string)
	StartFailed(err error)
	Restarting(reason string, delay time.Duration)
	Stopped()
	HealthCheckFailed(count, threshold int)
	HealthCheckRecovered()
	KubectlCommand(args string)
	KubectlOutput(stream, line string)
	PipeError(stream string, err error)
}

// Human-readable ANSI color codes. Only used when color output is enabled.
const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
	colorCyan   = "\033[36m"
	colorGray   = "\033[90m"
)

// HumanReporter prints compact, colored status lines meant for interactive
// terminal use.
type HumanReporter struct {
	mu    sync.Mutex
	out   io.Writer
	color bool
	level Level
}

// NewHumanReporter constructs a HumanReporter writing to out. Color output is
// automatically enabled when out is a terminal and NO_COLOR is not set.
func NewHumanReporter(out io.Writer, level Level) *HumanReporter {
	return &HumanReporter{out: out, color: supportsColor(out), level: level}
}

func supportsColor(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func (h *HumanReporter) printLine(min Level, color, icon, format string, args ...any) {
	if h.level > min {
		return
	}
	msg := fmt.Sprintf(format, args...)

	h.mu.Lock()
	defer h.mu.Unlock()
	if h.color {
		_, _ = fmt.Fprintf(h.out, "%s%s%s %s\n", color, icon, colorReset, msg)
	} else {
		_, _ = fmt.Fprintf(h.out, "%s %s\n", icon, msg)
	}
}

// Startup implements Reporter.
func (h *HumanReporter) Startup(count int) {
	h.printLine(LevelInfo, colorCyan, "▶", "starting %d port-forward(s)", count)
}

// ShuttingDown implements Reporter.
func (h *HumanReporter) ShuttingDown() {
	h.printLine(LevelInfo, colorCyan, "▶", "shutting down...")
}

// Stopped implements Reporter.
func (h *HumanReporter) Stopped() {
	h.printLine(LevelInfo, colorGreen, "✓", "stopped")
}

// Error implements Reporter.
func (h *HumanReporter) Error(msg string, err error) {
	h.printLine(LevelError, colorRed, "✗", "%s: %v", msg, err)
}

// ForForward implements Reporter.
func (h *HumanReporter) ForForward(name string) ForwardReporter {
	return &humanForwardReporter{parent: h, name: name}
}

type humanForwardReporter struct {
	parent *HumanReporter
	name   string
}

func (f *humanForwardReporter) line(min Level, color, icon, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	f.parent.printLine(min, color, icon, "%-20s %s", f.name, msg)
}

func (f *humanForwardReporter) Started(local, remote string) {
	f.line(LevelInfo, colorGreen, "✓", "started   %s → %s", local, remote)
}

func (f *humanForwardReporter) StartFailed(err error) {
	f.line(LevelError, colorRed, "✗", "failed to start: %v", err)
}

func (f *humanForwardReporter) Restarting(reason string, delay time.Duration) {
	f.line(LevelWarn, colorYellow, "↻", "restarting in %s (%s)", delay.Round(time.Second), reason)
}

func (f *humanForwardReporter) Stopped() {
	f.line(LevelInfo, colorRed, "■", "stopped")
}

func (f *humanForwardReporter) HealthCheckFailed(count, threshold int) {
	f.line(LevelWarn, colorYellow, "⚠", "health check failing (%d/%d)", count, threshold)
}

func (f *humanForwardReporter) HealthCheckRecovered() {
	f.line(LevelInfo, colorGreen, "✓", "health check recovered")
}

func (f *humanForwardReporter) KubectlCommand(args string) {
	f.line(LevelDebug, colorGray, "»", "kubectl %s", args)
}

func (f *humanForwardReporter) KubectlOutput(stream, line string) {
	f.line(LevelDebug, colorGray, "»", "%s: %s", stream, line)
}

func (f *humanForwardReporter) PipeError(stream string, err error) {
	f.line(LevelWarn, colorYellow, "⚠", "%s read error: %v", stream, err)
}

// SlogReporter forwards status updates to a structured slog.Logger. It
// preserves the previous fully structured logging behaviour, intended for
// automation and log aggregation (--log-json).
type SlogReporter struct {
	logger *slog.Logger
}

// NewSlogReporter constructs a SlogReporter wrapping logger.
func NewSlogReporter(logger *slog.Logger) *SlogReporter {
	return &SlogReporter{logger: logger}
}

// Startup implements Reporter.
func (s *SlogReporter) Startup(count int) {
	s.logger.Info("starting", slog.Int("forwards", count))
}

// ShuttingDown implements Reporter.
func (s *SlogReporter) ShuttingDown() {
	s.logger.Info("shutdown requested, stopping port forwards")
}

// Stopped implements Reporter.
func (s *SlogReporter) Stopped() {
	s.logger.Info("stopped")
}

// Error implements Reporter.
func (s *SlogReporter) Error(msg string, err error) {
	s.logger.Error(msg, slog.Any("error", err))
}

// ForForward implements Reporter.
func (s *SlogReporter) ForForward(name string) ForwardReporter {
	return &slogForwardReporter{logger: s.logger.With(slog.String("forward", name))}
}

type slogForwardReporter struct {
	logger *slog.Logger
}

func (f *slogForwardReporter) Started(local, remote string) {
	f.logger.Info("started", slog.String("local", local), slog.String("remote", remote))
}

func (f *slogForwardReporter) StartFailed(err error) {
	f.logger.Error("failed to start kubectl", slog.Any("error", err))
}

func (f *slogForwardReporter) Restarting(reason string, delay time.Duration) {
	f.logger.Warn("restart required", slog.String("reason", reason), slog.Duration("delay", delay))
}

func (f *slogForwardReporter) Stopped() {
	f.logger.Info("stopped")
}

func (f *slogForwardReporter) HealthCheckFailed(count, threshold int) {
	f.logger.Warn("health check failed", slog.Int("count", count), slog.Int("threshold", threshold))
}

func (f *slogForwardReporter) HealthCheckRecovered() {
	f.logger.Info("health check recovered")
}

func (f *slogForwardReporter) KubectlCommand(args string) {
	f.logger.Info("running kubectl", slog.String("args", args))
}

func (f *slogForwardReporter) KubectlOutput(stream, line string) {
	f.logger.Info("kubectl output", slog.String("stream", stream), slog.String("line", line))
}

func (f *slogForwardReporter) PipeError(stream string, err error) {
	f.logger.Warn("pipe read error", slog.String("stream", stream), slog.Any("error", err))
}
