package ui

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestHumanReporter_TopLevelMessages(t *testing.T) {
	var buf bytes.Buffer
	r := NewHumanReporter(&buf, LevelInfo)

	r.Startup(3)
	r.ShuttingDown()
	r.Stopped()
	r.Error("command failed", errors.New("boom"))

	out := buf.String()
	for _, want := range []string{
		"starting 3 port-forward(s)",
		"shutting down...",
		"stopped",
		"command failed: boom",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q does not contain %q", out, want)
		}
	}
}

func TestHumanReporter_ForwardMessages(t *testing.T) {
	var buf bytes.Buffer
	r := NewHumanReporter(&buf, LevelInfo)
	fr := r.ForForward("api")

	fr.Started("127.0.0.1:8080", "svc/api:80")
	fr.HealthCheckFailed(2, 3)
	fr.HealthCheckRecovered()
	fr.Restarting("kubectl exited", 2*time.Second)
	fr.Stopped()
	fr.StartFailed(errors.New("no such file"))

	out := buf.String()
	for _, want := range []string{
		"api",
		"started   127.0.0.1:8080 → svc/api:80",
		"health check failing (2/3)",
		"health check recovered",
		"restarting in 2s (kubectl exited)",
		"failed to start: no such file",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q does not contain %q", out, want)
		}
	}
}

func TestHumanReporter_LevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	r := NewHumanReporter(&buf, LevelWarn)
	fr := r.ForForward("api")

	// Info-level messages must be suppressed at LevelWarn.
	r.Startup(1)
	fr.Started("127.0.0.1:8080", "svc/api:80")
	fr.HealthCheckRecovered()

	if buf.Len() != 0 {
		t.Fatalf("expected no output at LevelWarn for info-level messages, got %q", buf.String())
	}

	// Warn-level messages must still be emitted.
	fr.HealthCheckFailed(1, 3)
	if buf.Len() == 0 {
		t.Fatal("expected health check failed message to be emitted at LevelWarn")
	}
}

func TestHumanReporter_DebugMessagesGatedByLevel(t *testing.T) {
	var buf bytes.Buffer
	r := NewHumanReporter(&buf, LevelInfo)
	fr := r.ForForward("api")

	fr.KubectlCommand("port-forward svc/api 8080:80")
	fr.KubectlOutput("stdout", "Forwarding from 127.0.0.1:8080 -> 80")
	if buf.Len() != 0 {
		t.Fatalf("expected debug messages to be suppressed at LevelInfo, got %q", buf.String())
	}

	debugReporter := NewHumanReporter(&buf, LevelDebug)
	debugFr := debugReporter.ForForward("api")
	debugFr.KubectlCommand("port-forward svc/api 8080:80")
	if !strings.Contains(buf.String(), "kubectl port-forward svc/api 8080:80") {
		t.Fatalf("expected kubectl command in output, got %q", buf.String())
	}
}

func TestHumanReporter_NoColorForNonTerminal(t *testing.T) {
	var buf bytes.Buffer
	r := NewHumanReporter(&buf, LevelInfo)
	r.Stopped()

	if strings.Contains(buf.String(), "\033[") {
		t.Errorf("expected no ANSI color codes for non-terminal writer, got %q", buf.String())
	}
}

func TestParseLevel(t *testing.T) {
	cases := map[string]Level{
		"debug":   LevelDebug,
		"info":    LevelInfo,
		"warn":    LevelWarn,
		"error":   LevelError,
		"unknown": LevelInfo,
		"":        LevelInfo,
	}
	for input, want := range cases {
		if got := ParseLevel(input); got != want {
			t.Errorf("ParseLevel(%q) = %v, want %v", input, got, want)
		}
	}
}
