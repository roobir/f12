package hosts

// Entries in the event log about hosts that come and go. They are no problems, so they end when they start.

import (
	"context"

	"github.com/roobir/f12/internal/store"
)

// Codes, stable like those in package watch.
const (
	HostJoined  = "HOST_JOINED"
	HostRemoved = "HOST_REMOVED"
)

func news(ctx context.Context, st *store.Store, code, id, name, message string) {
	st.AddNews(ctx, store.Incident{Code: code, Kind: "hosts", Object: id, Name: name, Message: message})
}
