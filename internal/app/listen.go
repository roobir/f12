package app

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/xds"
)

// stopWithin is how long open requests may take to finish on shutdown.
const stopWithin = 5 * time.Second

// serveXDS offers the configuration service to the Envoy beside this process, and takes its request log.
func serveXDS(ctx context.Context, g *errgroup.Group, x *xds.Server, requests *access.Buffer, path string) error {
	l, err := launcher.Listen(ctx, path)
	if err != nil {
		return err
	}
	// The UNIX socket has mode 0600 and never leaves the container, so TLS would add nothing.
	// By default gRPC closes connections that ping more often than every five minutes.
	pings := grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{MinTime: engine.PingEvery / 2, PermitWithoutStream: true})
	s := grpc.NewServer(pings) // nosemgrep: grpc-server-insecure-connection
	x.Register(ctx, s)
	requests.Register(s)
	g.Go(func() error { return s.Serve(l) })
	g.Go(func() error { <-ctx.Done(); s.Stop(); return nil })
	return nil
}

// serveReady tells the launcher how far this process is; it asks until the answer is "ready".
func serveReady(ctx context.Context, g *errgroup.Group, runDir, first string) (*atomic.Value, error) {
	status := &atomic.Value{}
	status.Store(first)
	l, err := launcher.Listen(ctx, filepath.Join(runDir, launcher.ReadySocket))
	if err != nil {
		return nil, err
	}
	serveHTTP(ctx, g, l, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(status.Load().(string))) // the launcher simply asks again
	}))
	return status, nil
}

func (c Config) listen(ctx context.Context, port int) (net.Listener, error) {
	return new(net.ListenConfig).Listen(ctx, "tcp", net.JoinHostPort(c.Bind, strconv.Itoa(port)))
}

// serveHTTP runs a server until ctx ends and then lets open requests finish.
func serveHTTP(ctx context.Context, g *errgroup.Group, l net.Listener, h http.Handler) {
	s := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 64 << 10,
		ErrorLog: slog.NewLogLogger(slog.Default().Handler(), slog.LevelDebug)} // mostly scanners and refused self-signed certificates
	g.Go(func() error {
		if err := s.Serve(l); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
	g.Go(func() error {
		<-ctx.Done()
		grace, cancel := context.WithTimeout(context.WithoutCancel(ctx), stopWithin)
		defer cancel()
		if err := s.Shutdown(grace); err != nil {
			return s.Close() // someone kept a connection open; the time is up
		}
		return nil
	})
}
