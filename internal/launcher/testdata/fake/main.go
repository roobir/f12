// Command fake stands in for f12 in the launcher tests. Its behaviour is fixed at build time, so
// every variant has its own digest, like real releases.
package main

import (
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"
)

var behaviour, version string

func main() {
	if behaviour == "crash" {
		os.Exit(3)
	}
	var status atomic.Value
	status.Store("ready")
	switch behaviour {
	case "hang":
		status.Store("starting")
	case "migrate":
		status.Store("migrating")
		time.AfterFunc(1500*time.Millisecond, func() { status.Store("ready") })
	case "crash-later":
		time.AfterFunc(150*time.Millisecond, func() { os.Exit(4) })
	}
	l, err := net.Listen("unix", filepath.Join(os.Getenv("RUN"), "ready.sock"))
	if err != nil {
		os.Exit(5)
	}
	go http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(status.Load().(string))) }))
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	<-stop
}
