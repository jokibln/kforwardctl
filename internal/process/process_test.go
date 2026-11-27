package process

import "testing"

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
