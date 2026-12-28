package api

// Whom CrowdSec kept out. The list holds addresses of visitors, so readers only see numbers.

import (
	"errors"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/crowdsec"
	"github.com/roobir/f12/internal/store"
)

const (
	listedPage     = 50
	listedRequests = 10
)

// listedNow says what F12 does with an address at this moment.
type listedNow struct {
	Listed  bool `json:"listed"`
	Allowed bool `json:"allowed"` // it is in a network that is never blocked
	crowdsec.Listing
}

func (s *Server) listedRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/crowdsec/visitors", auth.RoleAuditor, func(r *http.Request) (any, error) {
		q := r.URL.Query()
		f := store.ListedFilter{Site: q.Get("site"), Limit: listedPage}
		if v := q.Get("address"); v != "" {
			a, err := address(v)
			if err != nil {
				return nil, err
			}
			f.Client = a.String()
		}
		if v := q.Get("offset"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				return nil, httpError{http.StatusBadRequest, "offset must be a number"}
			}
			f.Offset = n
		}
		return s.Store.ListedVisitors(r.Context(), f)
	})
	s.read(mux, "GET /api/v1/crowdsec/requests", auth.RoleAuditor, func(r *http.Request) (any, error) {
		return s.Store.ListedRequests(r.Context(), r.URL.Query().Get("site"), r.URL.Query().Get("address"), listedRequests)
	})
	s.read(mux, "GET /api/v1/crowdsec/request/{id}", auth.RoleAuditor, func(r *http.Request) (any, error) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			return nil, httpError{http.StatusBadRequest, "this is not a support ID"}
		}
		found, err := s.Store.ListedByRequest(r.Context(), id.String())
		if errors.Is(err, store.ErrNotFound) {
			return []store.Listed{}, nil
		}
		return []store.Listed{found}, err
	})
	s.read(mux, "GET /api/v1/crowdsec/address", auth.RoleAuditor, s.listedAddress)
	s.read(mux, "GET /api/v1/crowdsec/counts", auth.RoleReader, func(r *http.Request) (any, error) {
		return s.Store.ListedCounts(r.Context(), time.Now().Add(-countAttacks))
	})
}

func address(text string) (netip.Addr, error) {
	a, err := netip.ParseAddr(text)
	if err != nil {
		return a, httpError{http.StatusBadRequest, "enter one address, such as 203.0.113.7"}
	}
	return a.Unmap().WithZone(""), nil
}

func (s *Server) listedAddress(r *http.Request) (any, error) {
	a, err := address(r.URL.Query().Get("address"))
	if err != nil {
		return nil, err
	}
	var out listedNow
	out.Listing, out.Listed = s.CrowdSec.Lookup(a)
	active, _ := s.Control.Active()
	if active.Config == nil || active.Config.Settings.CrowdSec == nil {
		return out, nil
	}
	welcome := slices.Concat(active.Config.Settings.CrowdSec.NeverBlock, active.Config.Settings.TrustedProxies)
	out.Allowed = slices.ContainsFunc(welcome, func(network string) bool {
		p, err := netip.ParsePrefix(network)
		return err == nil && p.Contains(a)
	})
	return out, nil
}
