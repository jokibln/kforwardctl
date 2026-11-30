package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alecthomas/kong"

	"github.com/jokibln/kforwardctl/configs"
	"github.com/jokibln/kforwardctl/internal/config"
)

type exitSignal struct{}

// renderHelp runs the CLI with the given args and returns everything kong
// printed. kong exits after printing help, which is intercepted here.
func renderHelp(t *testing.T, args ...string) string {
	t.Helper()

	var out bytes.Buffer
	opts := append(kongOptions(),
		kong.Writers(&out, &out),
		kong.Exit(func(int) { panic(exitSignal{}) }),
	)
	parser, err := kong.New(&CLI{}, opts...)
	if err != nil {
		t.Fatalf("kong.New: %v", err)
	}

	func() {
		defer func() {
			if r := recover(); r != nil {
				if _, ok := r.(exitSignal); !ok {
					panic(r)
				}
			}
		}()
		if _, err := parser.Parse(args); err != nil {
			t.Fatalf("Parse(%v): %v", args, err)
		}
	}()
	return out.String()
}

func TestHelpContent(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "root",
			args: []string{"--help"},
			want: []string{"kubectl", "Quick start:", "config example", "https://github.com/jokibln/kforwardctl", "NO_COLOR"},
		},
		{
			name: "up",
			args: []string{"up", "--help"},
			want: []string{"looked up in this order", ".kforwardctl.yaml", "XDG_CONFIG_HOME", "Examples:", "--log-level debug up"},
		},
		{
			name: "config example",
			args: []string{"config", "example", "--help"},
			want: []string{"Print an annotated example configuration", "Examples:"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderHelp(t, tt.args...)
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("help for %v is missing %q\n%s", tt.args, w, got)
				}
			}
		})
	}
}

func TestExampleConfigIsValid(t *testing.T) {
	var out bytes.Buffer
	if err := writeExample(&out); err != nil {
		t.Fatalf("writeExample: %v", err)
	}
	if !bytes.Equal(out.Bytes(), configs.Example) {
		t.Fatal("writeExample output differs from the embedded example")
	}

	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, out.Bytes(), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load example: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("example config is invalid: %v", err)
	}
}
