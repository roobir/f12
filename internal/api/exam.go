package api

// Testing the filter of a site with known attacks and ordinary requests, without the app.

import (
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/waf/exam"
)

// examine uses the saved settings, also those that are not live yet, so that people see what a change
// does before they publish it.
func (s *Server) examine(r *http.Request) (any, error) {
	cfg, err := s.Store.Draft(r.Context())
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(cfg.Sites, func(x model.Site) bool { return x.ID == r.PathValue("site") })
	if i < 0 {
		return nil, store.ErrNotFound
	}
	site := cfg.Sites[i]
	if site.Kind != model.KindHTTP {
		return nil, httpError{http.StatusConflict, "F12 does not decrypt this site, so it has no filter"}
	}
	in, err := s.Rules.Installation(r.Context())
	if err != nil {
		return nil, err
	}
	if !in.Available() {
		return nil, httpError{http.StatusConflict, "this F12 runs without the attack filter"}
	}
	profile := cfg.WAFProfile(site.WAF.ProfileID)
	result, err := exam.Run(r.Context(), site, profile, in.Filters(cfg)[0], exam.Options{Brief: r.URL.Query().Get("brief") != ""})
	if errors.Is(err, exam.ErrBusy) {
		return nil, httpError{http.StatusConflict, err.Error()}
	} else if err != nil {
		return nil, err
	}
	return struct {
		*exam.Result
		Site    string `json:"site"`
		Profile string `json:"profile"`
		Version string `json:"version"`
		At      int64  `json:"at"`
	}{result, site.Name, profile.Name, release.Current, time.Now().Unix()}, nil
}
