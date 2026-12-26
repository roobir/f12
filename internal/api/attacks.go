package api

// What the attack filter found. Events hold addresses of visitors, so readers do not see them.

import (
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/waf/report"
)

const (
	attacksPage  = 100
	countAttacks = 24 * time.Hour
	topRules     = 5
)

func (s *Server) attackRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/attacks", auth.RoleAuditor, s.attacks)
	s.read(mux, "GET /api/v1/attacks/report/{site}", auth.RoleAuditor, func(r *http.Request) (any, error) {
		b := report.New()
		err := s.Store.EachLearned(r.Context(), r.PathValue("site"), b.Add)
		return b.Report(), err
	})
	s.read(mux, "GET /api/v1/attacks/rules/{site}", auth.RoleAuditor, func(r *http.Request) (any, error) {
		return s.Store.TopRules(r.Context(), r.PathValue("site"), time.Now().Add(-countAttacks), topRules)
	})
	s.read(mux, "POST /api/v1/attacks/test/{site}", auth.RoleAuditor, s.examine)
	s.read(mux, "GET /api/v1/attacks/counts", auth.RoleReader, func(r *http.Request) (any, error) {
		return s.Store.AttackCounts(r.Context(), time.Now().Add(-countAttacks))
	})
}

func (s *Server) attacks(r *http.Request) (any, error) {
	q := r.URL.Query()
	f := store.AttackFilter{Site: q.Get("site"), Limit: attacksPage}
	var err error
	if v := q.Get("before"); v != "" {
		if f.Before, err = strconv.ParseInt(v, 10, 64); err != nil {
			return nil, httpError{http.StatusBadRequest, "before must be the number of an event"}
		}
	}
	if q.Get("trial") != "" { // only what the rules on trial found
		if f.Trial, err = s.Rules.OnTrial(r.Context()); err != nil || f.Trial == "" {
			return []store.Attack{}, err
		}
	}
	if v := q.Get("request"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			return nil, httpError{http.StatusBadRequest, "a support ID looks like 1b4e28ba-2fa1-41d2-883f-0016d3cca427"}
		}
		f.Request = id.String()
	}
	if v := q.Get("blocked"); v != "" {
		blocked, err := strconv.ParseBool(v)
		if err != nil {
			return nil, httpError{http.StatusBadRequest, "blocked must be true or false"}
		}
		f.Blocked = &blocked
	}
	return s.Store.Attacks(r.Context(), f)
}
