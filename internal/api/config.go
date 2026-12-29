package api

// Editing the draft, publishing it and going back to an earlier version.

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/openapi"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/xds"
)

const historyLength = 100

func (s *Server) configRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/draft", auth.RoleReader, func(r *http.Request) (any, error) { return s.Store.Objects(r.Context()) })
	s.change(mux, "PUT /api/v1/draft", auth.RoleOperator, "changed draft", s.putObjects)
	s.change(mux, "DELETE /api/v1/draft/{kind}/{id}", auth.RoleOperator, "deleted from draft", s.deleteObject)
	s.read(mux, "GET /api/v1/changes", auth.RoleReader, s.changes)
	s.change(mux, "POST /api/v1/discard", auth.RoleOperator, "discarded draft", func(r *http.Request) (string, any, error) {
		active, _ := s.Control.Active()
		return version(active.Seq), nil, s.Store.ReplaceDraft(r.Context(), active.Config)
	})
	s.change(mux, "POST /api/v1/publish", auth.RoleOperator, "published", s.publish)
	s.read(mux, "GET /api/v1/snapshots", auth.RoleReader, func(r *http.Request) (any, error) {
		return s.Store.Snapshots(r.Context(), historyLength)
	})
	s.change(mux, "POST /api/v1/snapshots/{seq}/rollback", auth.RoleOperator, "rolled back to", s.rollback)
}

func version(seq int64) string { return "version " + strconv.FormatInt(seq, 10) }

func (s *Server) putObjects(r *http.Request) (string, any, error) {
	var in []store.Object
	if err := decodeUpTo(r, &in, 2*openapi.MaxFile); err != nil { // a list of endpoints can have many schemas
		return "", nil, err
	}
	if len(in) == 0 {
		return "", nil, httpError{http.StatusBadRequest, "nothing to save"}
	}
	target := in[0].Kind + "/" + in[0].ID
	if len(in) > 1 {
		target += " and " + strconv.Itoa(len(in)-1) + " more"
	}
	if err := s.Store.PutAll(r.Context(), in); err != nil {
		return "", nil, err
	}
	objects, err := s.Store.Objects(r.Context())
	return target, objects, err
}

func (s *Server) deleteObject(r *http.Request) (string, any, error) {
	kind, id := r.PathValue("kind"), r.PathValue("id")
	v, err := strconv.Atoi(r.URL.Query().Get("version"))
	if err != nil {
		return "", nil, httpError{http.StatusBadRequest, "the version to delete is missing"}
	}
	return kind + "/" + id, nil, s.Store.Delete(r.Context(), kind, id, v)
}

func (s *Server) changes(r *http.Request) (any, error) {
	draft, err := s.Store.Draft(r.Context())
	if err != nil {
		return nil, err
	}
	active, _ := s.Control.Active()
	return store.Diff(active.Config, draft)
}

func (s *Server) publish(r *http.Request) (string, any, error) {
	var in struct{ Comment string }
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	snap, err := s.Control.Commit(r.Context(), currentUser(r).Name, in.Comment)
	if err != nil {
		s.refused(r, err)
		return "", nil, err
	}
	return version(snap.Seq), snap, nil
}

func (s *Server) rollback(r *http.Request) (string, any, error) {
	seq, err := strconv.ParseInt(r.PathValue("seq"), 10, 64)
	if err != nil || seq < 1 {
		return "", nil, httpError{http.StatusBadRequest, "choose a version from the list"}
	}
	snap, err := s.Control.Rollback(r.Context(), seq, currentUser(r).Name)
	s.refused(r, err)
	return version(seq), snap, err
}

// refused notes settings that a proxy did not accept, or that failed on the first host. What F12 itself finds
// wrong before that only concerns the person who publishes.
func (s *Server) refused(r *http.Request, err error) {
	if errors.Is(err, xds.ErrRejected) || errors.Is(err, hosts.ErrHeldBack) {
		s.Store.AddNews(r.Context(), store.Incident{Code: "SETTINGS_REFUSED", Kind: "settings", Name: "New settings",
			Message: "New settings from " + currentUser(r).Name + " were not published, and the ones before stay: " + err.Error()})
	}
}
