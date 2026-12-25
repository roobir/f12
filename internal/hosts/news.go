package hosts

// Entries in the event log about hosts that come and go. They are no problems, so they end when they start.

import (
	"context"
	"log/slog"
	"time"

	"github.com/roobir/f12/internal/store"
)

// Codes, stable like those in package watch.
const (
	HostJoined  = "HOST_JOINED"
	HostRemoved = "HOST_REMOVED"
)

// news writes to the log of F12 too. It only logs a failure: what it tells about has happened anyway.
func news(ctx context.Context, st *store.Store, code, id, name, message string) {
	slog.Info("news", "code", code, "object", name, "message", message)
	now := time.Now().Unix()
	_, err := st.StartIncident(ctx, store.Incident{Code: code, Severity: "info", Kind: "hosts", Object: id, Name: name, Message: message, Started: now, Ended: now})
	if err != nil {
		slog.Error("could not write the event log", "code", code, "err", err)
	}
}
