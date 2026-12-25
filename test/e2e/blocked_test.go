package e2e

// The page with a support ID, for everything that keeps visitors out.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
)

var supportID = regexp.MustCompile(`<dd>([A-Z]-)?([0-9a-f-]{36})</dd>`)

func TestBlockedVisitorsGetASupportID(t *testing.T) {
	r := start(t)
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("the app says no"))
	}))
	t.Cleanup(app.Close)
	r.put("pools", "p", pool("p", member(t, app)))
	away := site("away", "away.test", "p")
	away.AllowFrom = []string{"198.51.100.0/24"}
	rule := site("rule", "rule.test", "p")
	rule.Rules = []model.Rule{{Name: "admin", PathKind: "prefix", Path: "/admin", Action: "deny"}}
	limit := site("limit", "limit.test", "p")
	limit.Limit = &model.Limit{Requests: 1, Seconds: 3600}
	for _, s := range []model.Site{away, rule, limit} {
		r.put("sites", s.ID, s)
	}
	r.commit()
	r.get(r.url("limit.test", "/")) // the only one it may send

	for _, x := range []struct {
		host, path, mark string
		status           int
	}{{"away.test", "/", "A-", 403}, {"rule.test", "/admin", "R-", 403}, {"limit.test", "/", "T-", 429}} {
		res, body := r.get(r.url(x.host, x.path), "Accept", "text/html,*/*", "X-Request-Id", "mine")
		id := supportID.FindStringSubmatch(body)
		if res.StatusCode != x.status || id == nil || id[1] != x.mark || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
			t.Errorf("%s%s: %d %v\n%s", x.host, x.path, res.StatusCode, res.Header, body)
		}
		if res.Header.Get("Cache-Control") != "no-store" || strings.Contains(body, "%") || strings.Contains(body, "TITLE") {
			t.Errorf("%s: %v\n%s", x.host, res.Header, body)
		}
		var short struct{ Error, SupportID, Time string }
		if _, body := r.get(r.url(x.host, x.path)); json.Unmarshal([]byte(body), &short) != nil || !strings.HasPrefix(short.SupportID, x.mark) || len(short.SupportID) != 38 || short.Time == "" {
			t.Errorf("a program at %s gets %q", x.host, body)
		}
	}
	if res, body := r.get(r.url("rule.test", "/"), "Accept", "text/html"); res.StatusCode != 403 || body != "the app says no" {
		t.Errorf("the answer of an app was replaced: %d %q", res.StatusCode, body)
	}
}
