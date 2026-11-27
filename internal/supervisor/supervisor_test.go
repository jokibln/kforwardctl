package supervisor

import (
	"context"
	"testing"
	"time"
)

func TestNextBackoff(t *testing.T) {
	tests := []struct {
		name         string
		current, max time.Duration
		want         time.Duration
	}{
		{"doubles", time.Second, 10 * time.Second, 2 * time.Second},
		{"caps at max", 8 * time.Second, 10 * time.Second, 10 * time.Second},
		{"stays at max", 10 * time.Second, 10 * time.Second, 10 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nextBackoff(tt.current, tt.max); got != tt.want {
				t.Fatalf("nextBackoff(%v, %v) = %v, want %v", tt.current, tt.max, got, tt.want)
			}
		})
	}
}

func TestSleepOrDone(t *testing.T) {
	if !sleepOrDone(context.Background(), time.Millisecond) {
		t.Fatal("expected true when the timer elapses")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if sleepOrDone(ctx, time.Hour) {
		t.Fatal("expected false when the context is cancelled")
	}
}
