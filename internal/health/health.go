package health

import (
	"net"
	"strconv"
	"time"
)

// CheckTCPPort attempts a TCP connection to address:port within timeout.
// It returns true if the connection succeeds (and is immediately closed),
// false otherwise. IPv6 addresses are handled via net.JoinHostPort.
func CheckTCPPort(address string, port int, timeout time.Duration) bool {
	target := net.JoinHostPort(address, strconv.Itoa(port))
	conn, err := net.DialTimeout("tcp", target, timeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}
