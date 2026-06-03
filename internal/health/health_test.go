package health

import (
	"net"
	"strconv"
	"testing"
	"time"
)

func TestCheckTCPPort_Open(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = ln.Close() }()

	_, portStr, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("split host port: %v", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("atoi: %v", err)
	}

	if !CheckTCPPort("127.0.0.1", port, 500*time.Millisecond) {
		t.Fatal("CheckTCPPort returned false for an open port")
	}
}

func TestCheckTCPPort_Closed(t *testing.T) {
	// Bind, capture the port, then close, so the port is almost certainly free.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	_, portStr, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("split host port: %v", err)
	}
	if err := ln.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("atoi: %v", err)
	}

	if CheckTCPPort("127.0.0.1", port, 200*time.Millisecond) {
		t.Fatal("CheckTCPPort returned true for a closed port")
	}
}
