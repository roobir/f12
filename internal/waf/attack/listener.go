package attack

// The receiving side, in F12 or in the agent of another host.

import (
	"bufio"
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"os"
)

// Socket is the name of the socket in the run directory.
const Socket = "attacks.sock"

const maxLine = 64 << 10

// Listen receives events until ctx ends. take must not block for long: Envoy's side drops events
// while it waits.
func Listen(ctx context.Context, socket string, take func(Event)) error {
	_ = os.Remove(socket) // left behind by a crash
	l, err := (&net.ListenConfig{}).Listen(ctx, "unix", socket)
	if err != nil {
		return err
	}
	if err := os.Chmod(socket, 0o600); err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = l.Close() })
	defer stop()
	for {
		conn, err := l.Accept()
		if ctx.Err() != nil {
			return nil
		} else if err != nil {
			return err
		}
		go receive(ctx, conn, take)
	}
}

func receive(ctx context.Context, conn net.Conn, take func(Event)) {
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	defer conn.Close()
	lines := bufio.NewScanner(conn)
	lines.Buffer(nil, maxLine)
	for lines.Scan() {
		var e Event
		if err := json.Unmarshal(lines.Bytes(), &e); err != nil {
			slog.Warn("the firewall sent an event that is not readable", "err", err)
			continue
		}
		take(e)
	}
}
