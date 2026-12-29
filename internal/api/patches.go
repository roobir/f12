package api

// Virtual patches: the list, what each of them found, and newer lists. What a patch does is a setting, like
// everything about traffic, so it changes in the draft and goes live when that is published.

import (
	"net/http"
	"time"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/patch"
)

const countPatches = 30 * 24 * time.Hour // as long as events are kept

type patchList struct {
	Version string        `json:"version"`
	Patches []patch.Entry `json:"patches"`
}

func (s *Server) patchRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/patches", auth.RoleReader, func(*http.Request) (any, error) {
		c := s.Rules.Patches()
		return patchList{c.Version, c.Entries()}, nil
	})
	s.read(mux, "GET /api/v1/patches/counts", auth.RoleReader, func(r *http.Request) (any, error) {
		return s.Store.PatchCounts(r.Context(), s.Rules.Patches(), time.Now().Add(-countPatches))
	})
	s.read(mux, "GET /api/v1/patches/offer", auth.RoleOperator, func(r *http.Request) (any, error) {
		offer, err := s.Rules.CheckPatches(r.Context())
		if err != nil {
			return nil, httpError{http.StatusBadGateway, err.Error()}
		}
		return offer, nil
	})
	s.change(mux, "POST /api/v1/patches/offer/{version}", auth.RoleAdmin, "installed virtual patches", func(r *http.Request) (string, any, error) {
		return r.PathValue("version"), nil, s.Rules.FetchPatches(r.Context(), r.PathValue("version"))
	})
	s.change(mux, "POST /api/v1/patches/file", auth.RoleAdmin, "installed uploaded virtual patches", func(r *http.Request) (string, any, error) {
		var in struct {
			Data []byte `json:"data"`
		}
		if err := decodeUpTo(r, &in, 2*patch.MaxFile); err != nil { // base64 takes a third more
			return "", nil, err
		}
		version, err := s.Rules.AddPatches(r.Context(), in.Data)
		return version, nil, err
	})
}
