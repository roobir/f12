package syslog

import (
	"syscall"

	"golang.org/x/sys/unix"
)

// limitUnconfirmed makes a connection fail when the server stops confirming. Linux alone waits for a quarter of an hour.
func limitUnconfirmed(_, _ string, c syscall.RawConn) error {
	return c.Control(func(fd uintptr) { // where it does not work, a break is only noticed later
		_ = unix.SetsockoptInt(int(fd), unix.IPPROTO_TCP, unix.TCP_USER_TIMEOUT, int(giveUp.Milliseconds()))
	})
}
