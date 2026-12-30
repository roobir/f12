package live

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"time"

	"github.com/roobir/f12/internal/engine"
)

// reading is the raw state of Envoy's counters at one moment.
type reading struct {
	at           time.Time
	sites        map[string]counters
	pools        map[string][]Member
	scriptErrors int64
	connections  int64
}

type counters struct {
	total, errors, gateway, refused, listed int64
	millis                                  float64
}

// since turns two readings into rates. Counters restart at zero with Envoy, so a lower value
// than before counts from zero.
func (r reading) since(before *reading) Sample {
	s := Sample{At: r.at.UnixMilli(), Engine: true, Sites: map[string]Site{}, Pools: r.pools, ScriptErrors: r.scriptErrors, Connections: r.connections}
	for id, now := range r.sites {
		site := Site{Millis: now.millis}
		if before != nil {
			was, secs := before.sites[id], r.at.Sub(before.at).Seconds()
			if now.total < was.total {
				was = counters{}
			}
			site.PerSecond, site.Errors = float64(now.total-was.total)/secs, float64(max(0, now.errors-was.errors))/secs
			site.Refused = float64(max(0, now.refused-was.refused)) / secs
			site.Listed = float64(max(0, now.listed-was.listed)) / secs
		}
		s.Listed += now.listed
		s.Sites[id] = site
	}
	return s
}

// scriptStat counts the failures of scripts, for all sites together.
const scriptStat = "http.f12.lua.script.errors"

const connectionStat = "server.total_connections"

type envoy struct{ socket string }

// siteStat finds what Envoy counts for a route, for the request limits of a site, and for its policy
// about listed addresses. "completed" includes requests that no backend answered; "total" does
// not, but it exists before the first request, and so shows which sites are live.
var siteStat = regexp.MustCompile(`^(?:vhost|site|http\.f12\.rbac\.listed\.policy)\.([a-z0-9-]+)\.` +
	`(?:route\.site\.upstream_rq_|http_local_rate_limit\.rate_)?(completed|total|5xx|502|503|504|time|limited|denied|shadow_denied)$`)

func (e envoy) read(ctx context.Context) (reading, error) {
	r := reading{at: time.Now(), sites: map[string]counters{}}
	raw, err := engine.Get(ctx, e.socket, "/stats?format=json&filter="+url.QueryEscape(siteStat.String()+"|^(?:"+regexp.QuoteMeta(scriptStat)+"|"+regexp.QuoteMeta(connectionStat)+")$"))
	if err != nil {
		return r, err
	}
	if err := r.addStats([]byte(raw)); err != nil {
		return r, fmt.Errorf("read Envoy statistics: %w", err)
	}
	if raw, err = engine.Get(ctx, e.socket, "/clusters?format=json"); err != nil {
		return r, err
	}
	r.pools, err = parsePools([]byte(raw))
	return r, err
}

func (r *reading) addStats(raw []byte) error {
	var doc struct {
		Stats []struct {
			Name       string
			Value      int64
			Histograms *struct {
				Supported []float64 `json:"supported_quantiles"`
				Computed  []struct {
					Name   string
					Values []struct{ Interval *float64 }
				} `json:"computed_quantiles"`
			}
		}
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return err
	}
	set := func(name string, value float64) {
		m := siteStat.FindStringSubmatch(name)
		if m == nil {
			return
		}
		c := r.sites[m[1]]
		switch m[2] {
		case "completed":
			c.total = int64(value)
		case "5xx":
			c.errors = int64(value)
		case "502", "503", "504":
			c.gateway += int64(value)
		case "limited":
			c.refused = int64(value)
		case "denied", "shadow_denied": // a policy only uses one of them at a time
			c.listed += int64(value)
		case "time":
			c.millis = value
		}
		r.sites[m[1]] = c
	}
	for _, s := range doc.Stats {
		switch s.Name {
		case scriptStat:
			r.scriptErrors = s.Value
		case connectionStat:
			r.connections = s.Value
		}
		if s.Histograms == nil {
			set(s.Name, float64(s.Value))
			continue
		}
		for _, h := range s.Histograms.Computed {
			for i, q := range s.Histograms.Supported {
				if q == 50 && i < len(h.Values) && h.Values[i].Interval != nil {
					set(h.Name, *h.Values[i].Interval)
				}
			}
		}
	}
	return nil
}
