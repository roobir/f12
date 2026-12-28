package syslog

// Requests of visitors. They only exist in memory, so an outage of the server loses some; the count says how many.

import (
	"maps"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/access"
)

func (s *Service) buffers() map[string]*access.Buffer {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := maps.Clone(s.remote)
	out[""] = &s.local
	return out
}

func (s *Service) drain() {
	for _, b := range s.buffers() {
		b.Take(1 << 30)
	}
}

func (s *Service) requests(settings Settings) error {
	if !settings.Requests && !settings.Attacks {
		s.drain()
		return nil
	}
	for node, b := range s.buffers() {
		found, dropped := b.Take(batch)
		if settings.Requests {
			s.count(0, dropped)
		} else {
			found = onePerVisitor(found)
		}
		for i, r := range found {
			if err := s.send(request(r, s.siteAt(r.Host), node)); err != nil {
				s.count(0, int64(len(found)-i))
				return err
			}
		}
	}
	return nil
}

// onePerVisitor keeps the first request of each listed address to each host in this round, as those that CrowdSec
// keeps out can send many. Without the export of all requests, Envoy reports no others.
func onePerVisitor(all []access.Request) []access.Request {
	type visit struct{ client, host string }
	seen := map[visit]bool{}
	return slices.DeleteFunc(all, func(r access.Request) bool {
		v := visit{r.Client, r.Host}
		again := seen[v]
		seen[v] = true
		return again || r.Listed == ""
	})
}

func (s *Service) siteName(id string) string {
	for _, site := range s.Config().Sites {
		if site.ID == id {
			return site.Name
		}
	}
	return id
}

// siteAt finds the site of a hostname as Envoy does: the exact name, or the longest wildcard.
func (s *Service) siteAt(host string) string {
	host = strings.ToLower(host)
	if i := strings.LastIndexByte(host, ':'); i >= 0 && !strings.HasSuffix(host, "]") {
		host = host[:i]
	}
	name, best := "", 0
	for _, site := range s.Config().Sites {
		for _, h := range site.Hostnames {
			if h == host {
				return site.Name
			}
			if suffix, ok := strings.CutPrefix(h, "*"); ok && strings.HasSuffix(host, suffix) && len(suffix) > best {
				name, best = site.Name, len(suffix)
			}
		}
	}
	return name
}
