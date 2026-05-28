package main

import (
	"fmt"
	"net"
	"time"
)

func CheckTCPPort(address string, port int, timeout time.Duration) bool {
	target := fmt.Sprintf("%s:%d", address, port)
	conn, err := net.DialTimeout("tcp", target, timeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}
