package api

// Looking into certificates: what is in them, which sites use them, and what visitors really get.

import (
	"net/http"
	"slices"

	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/served"
	"github.com/roobir/f12/internal/store"
)

type siteRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type certificateView struct {
	store.Certificate
	Sites []siteRef `json:"sites"` // live ones with a name that it covers
}

func (s *Server) listCertificates(r *http.Request) (any, error) {
	list, err := s.Store.Certificates(r.Context())
	out := make([]certificateView, len(list))
	for i, c := range list {
		out[i] = certificateView{c, s.sitesOf(c)}
	}
	return out, err
}

// covered returns the live sites that a certificate can serve, each with the names that it covers.
func (s *Server) covered(c store.Certificate, use func(model.Site, []string)) {
	active, _ := s.Control.Active()
	if active == nil {
		return
	}
	for _, site := range active.Config.Sites {
		if site.Kind != model.KindHTTP || !site.Enabled {
			continue
		}
		names := slices.DeleteFunc(slices.Clone(site.Hostnames), func(h string) bool {
			return !slices.ContainsFunc(c.Names, func(n string) bool { return model.CertCovers(n, h) })
		})
		if len(names) > 0 {
			use(site, names)
		}
	}
}

func (s *Server) sitesOf(c store.Certificate) []siteRef {
	out := []siteRef{}
	s.covered(c, func(site model.Site, _ []string) { out = append(out, siteRef{site.ID, site.Name}) })
	return out
}

func (s *Server) lookIntoCertificate(r *http.Request) (any, error) {
	c, err := s.Store.Certificate(r.Context(), r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	out := struct {
		certificateView
		Chain []certs.Detail `json:"chain"`
	}{certificateView{*c, s.sitesOf(*c)}, []certs.Detail{}}
	if c.Chain != "" {
		out.Chain, err = certs.Describe([]byte(c.Chain))
	}
	return out, err
}

// inspectCertificate shows what someone is about to import. With a key it also checks that they fit.
func (s *Server) inspectCertificate(r *http.Request) (any, error) {
	var in struct{ Chain, Key string }
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	chain, err := certs.Describe([]byte(in.Chain))
	if err != nil {
		return nil, httpError{http.StatusUnprocessableEntity, err.Error()}
	}
	problem := ""
	if in.Key != "" {
		if _, err := certs.Parse([]byte(in.Chain), []byte(in.Key)); err != nil {
			problem = err.Error()
		}
	}
	return map[string]any{"chain": chain, "problem": problem, "sites": s.sitesOf(store.Certificate{Names: chain[0].Names})}, nil
}

// served is what one host shows for one name.
type servedName struct {
	Host string `json:"host"` // empty: this control host
	Name string `json:"name"`
	// State is same, other, none for no certificate at all, or waiting until the host has answered.
	State string `json:"state"`
}

// servedCertificate asks every host that serves a site of this certificate. The other hosts answer
// within seconds, so the page asks again until nothing is waiting.
func (s *Server) servedCertificate(r *http.Request) (any, error) {
	c, err := s.Store.Certificate(r.Context(), r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	about, err := certs.Describe([]byte(c.Chain))
	if err != nil {
		return []servedName{}, nil //nolint:nilerr // it was not issued yet
	}
	byGroup := map[string][]string{}
	s.covered(*c, func(site model.Site, names []string) {
		for _, g := range site.HostGroups() {
			byGroup[g] = append(byGroup[g], names...)
		}
	})
	shown := s.Hosts.Check(byGroup)
	if own := byGroup[model.DefaultGroup]; s.LocalEngine && len(own) > 0 {
		shown = append([]hosts.Shown{{Names: served.Look(r.Context(), s.HTTPS, own), Group: model.DefaultGroup}}, shown...)
	}
	out := []servedName{}
	for _, h := range shown {
		names := byGroup[h.Group]
		for _, n := range names[:min(len(names), served.MaxNames)] {
			found, answered := h.Names[n]
			out = append(out, servedName{h.Host, n, compared(found, answered, about[0].SHA256)})
		}
	}
	return out, nil
}

func compared(found string, answered bool, want string) string {
	switch {
	case !answered:
		return "waiting"
	case found == "":
		return "none"
	case found == want:
		return "same"
	}
	return "other"
}
