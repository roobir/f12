package api

// Endpoints: reading descriptions, ready-made lists, and what F12 learned from traffic. The lists themselves are settings like all
// others.

import (
	"net/http"
	"slices"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/learn"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/openapi"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/waf"
)

func (s *Server) endpointRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/endpoints/known", auth.RoleReader, func(*http.Request) (any, error) { return openapi.Known(), nil })
	s.read(mux, "POST /api/v1/endpoints/import", auth.RoleOperator, importEndpoints)
	s.read(mux, "POST /api/v1/endpoints/try", auth.RoleReader, tryEndpoint)
	s.read(mux, "GET /api/v1/endpoints/learned/{site}", auth.RoleAuditor, s.learned)
	s.change(mux, "DELETE /api/v1/endpoints/learned/{site}", auth.RoleOperator, "cleared learned endpoints", func(r *http.Request) (string, any, error) {
		return r.PathValue("site"), nil, s.Store.Learned.Forget(r.PathValue("site"))
	})
}

// importEndpoints only reads a description. What comes out is saved like any other change.
func importEndpoints(r *http.Request) (any, error) {
	var in struct {
		Data []byte `json:"data"`
	}
	if err := decodeUpTo(r, &in, 2*openapi.MaxFile); err != nil { // base64 takes a third more
		return nil, err
	}
	out, err := openapi.Read(in.Data)
	if err != nil {
		return nil, httpError{http.StatusUnprocessableEntity, err.Error()}
	}
	return out, nil
}

// tryEndpoint says which endpoint of a list, saved or not, takes a request.
func tryEndpoint(r *http.Request) (any, error) {
	var in struct {
		List   model.EndpointList `json:"list"`
		Method string             `json:"method"`
		Path   string             `json:"path"`
	}
	if err := decodeUpTo(r, &in, 2*openapi.MaxFile); err != nil {
		return nil, err
	}
	in.List.ID = "x"
	if p := (&model.Config{Endpoints: []model.EndpointList{in.List}}).EndpointProblems(); len(p) > 0 {
		return nil, p
	}
	return map[string]int{"endpoint": waf.Choose(&in.List, in.Path, in.Method)}, nil
}

// learned compares what was seen with the list in the draft, so that it gets shorter while somebody works on it.
func (s *Server) learned(r *http.Request) (any, error) {
	cfg, err := s.Store.Draft(r.Context())
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(cfg.Sites, func(x model.Site) bool { return x.ID == r.PathValue("site") })
	if i < 0 {
		return nil, store.ErrNotFound
	}
	pages := s.Store.Learned.Pages(cfg.Sites[i].ID)
	return struct {
		Pages       int                `json:"pages"`
		Suggestions []learn.Suggestion `json:"suggestions"`
	}{len(pages), learn.Suggest(pages, cfg.EndpointList(cfg.Sites[i].WAF.EndpointsID))}, nil
}
