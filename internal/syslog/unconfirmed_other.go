//go:build !linux

package syslog

import "syscall"

// limitUnconfirmed only exists on Linux, where F12 runs.
func limitUnconfirmed(_, _ string, _ syscall.RawConn) error { return nil }
