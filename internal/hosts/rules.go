package hosts

// Rule packs for the other hosts.

import (
	"errors"
	"net/http"

	"github.com/roobir/f12/internal/store"
)

// rules hands out a pack. The settings of the host say which one it needs, and with what content.
func (s *Service) rules(w http.ResponseWriter, r *http.Request, _ *store.Host) {
	archive, err := s.store.RulepackArchive(r.Context(), r.PathValue("version"))
	if errors.Is(err, store.ErrNotFound) {
		http.Error(w, "these rules are not here any more", http.StatusNotFound)
		return
	} else if err != nil {
		failed(w, "read firewall rules", err)
		return
	}
	w.Header().Set("Content-Type", "application/gzip")
	_, _ = w.Write(archive) //nolint:gosec // binary, and never for a browser; the host asks again if it is lost
}
