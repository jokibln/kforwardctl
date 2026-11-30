package process

import (
	"errors"
	"strings"
	"testing"
)

func TestEnsureKubectl(t *testing.T) {
	found := func(string) (string, error) { return "/usr/bin/kubectl", nil }
	if err := ensureKubectl(found); err != nil {
		t.Fatalf("ensureKubectl returned error when kubectl exists: %v", err)
	}

	missing := func(string) (string, error) { return "", errors.New("not found") }
	err := ensureKubectl(missing)
	if err == nil || !strings.Contains(err.Error(), "kubectl not found in PATH") {
		t.Fatalf("ensureKubectl error = %v, want 'kubectl not found in PATH'", err)
	}
}

func TestShellJoin(t *testing.T) {
	got := shellJoin([]string{"-n", "my ns", "port-forward"})
	want := `"-n" "my ns" "port-forward"`
	if got != want {
		t.Fatalf("shellJoin = %q, want %q", got, want)
	}
	if got := shellJoin(nil); got != "" {
		t.Fatalf("shellJoin(nil) = %q, want empty", got)
	}
}

func TestShouldSuppressKubectlLine(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{"", true},
		{"   ", true},
		{"Handling connection for 8080", true},
		{"Forwarding from 127.0.0.1:8080 -> 80", false},
		{"error: lost connection to pod", false},
	}
	for _, tt := range tests {
		if got := shouldSuppressKubectlLine(tt.line); got != tt.want {
			t.Errorf("shouldSuppressKubectlLine(%q) = %v, want %v", tt.line, got, tt.want)
		}
	}
}
