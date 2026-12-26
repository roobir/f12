package api

// Exporting and importing an installation.

import (
	"net/http"
	"slices"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/bundle"
	"github.com/roobir/f12/internal/store"
)

func (s *Server) bundleRoutes(mux *http.ServeMux) {
	s.change(mux, "POST /api/v1/bundle/export", auth.RoleAdmin, "exported a bundle", s.exportBundle)
	s.change(mux, "POST /api/v1/bundle/inspect", auth.RoleAdmin, "opened a bundle", s.inspectBundle)
	s.change(mux, "POST /api/v1/bundle/import", auth.RoleAdmin, "imported a bundle", s.importBundle)
}

// maxBundle has room for thousands of certificates.
const maxBundle = 64 << 20

type bundleFile struct {
	Data []byte `json:"data"` // encrypted
}

// exportBundle hands out every secret F12 has, if only encrypted, so an open browser is not enough.
func (s *Server) exportBundle(r *http.Request) (string, any, error) {
	var in struct{ Password, Code, Passphrase string }
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	if err := auth.CheckPassword(in.Passphrase); err != nil {
		return "", nil, httpError{http.StatusBadRequest, "passphrase: " + err.Error()}
	}
	if err := s.confirm(r, currentUser(r), in.Password, in.Code); err != nil {
		return "", nil, err
	}
	b, err := bundle.Collect(r.Context(), s.Store, s.ACME)
	if err != nil {
		return "", nil, err
	}
	data, err := b.Seal(in.Passphrase)
	if err == nil {
		s.Store.AddNews(r.Context(), store.Incident{Code: "EXPORT_MADE", Kind: "system", Name: "Export", Message: currentUser(r).Name + " exported the settings, with all keys and passwords in an encrypted file."})
	}
	return "", bundleFile{data}, err
}

func (s *Server) inspectBundle(r *http.Request) (string, any, error) {
	var in struct {
		bundleFile
		Passphrase string
	}
	if err := decodeUpTo(r, &in, maxBundle); err != nil {
		return "", nil, err
	}
	b, err := bundle.Open(in.Data, in.Passphrase)
	if err != nil {
		return "", nil, err
	}
	return "", b.Summary(), nil
}

func (s *Server) importBundle(r *http.Request) (string, any, error) {
	var in struct {
		bundleFile
		Passphrase, Mode string
		Lab              bool
	}
	if err := decodeUpTo(r, &in, maxBundle); err != nil {
		return "", nil, err
	}
	if !slices.Contains([]string{"replace", "merge"}, in.Mode) {
		return "", nil, httpError{http.StatusBadRequest, "the mode must be replace or merge"}
	}
	b, err := bundle.Open(in.Data, in.Passphrase)
	if err != nil {
		return "", nil, err
	}
	notes, err := b.Import(r.Context(), s.Store, s.ACME, bundle.Options{Merge: in.Mode == "merge", Lab: in.Lab})
	target := in.Mode
	if in.Lab {
		target += ", as a lab copy"
	}
	return target, map[string][]string{"notes": append([]string{}, notes...)}, err
}
