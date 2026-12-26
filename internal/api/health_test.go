package api

// What the dashboard and the event log get.

import (
	"strings"
	"testing"

	"github.com/roobir/f12/internal/store"
)

func TestHealthAndEvents(t *testing.T) {
	r := newRig(t)
	r.setUp()
	if out := r.expect(200, "GET", "/api/v1/health", ""); !strings.Contains(out, `"disk":`) || !strings.Contains(out, `"problems":[]`) || strings.Contains(out, "saveProblem") {
		t.Error(out)
	}
	if _, err := r.store.StartIncident(t.Context(), store.Incident{Code: "SITE_DOWN", Name: "shop", Started: 1}); err != nil {
		t.Fatal(err)
	}
	if out := r.expect(200, "GET", "/api/v1/events", ""); !strings.Contains(out, `"SITE_DOWN"`) {
		t.Error(out)
	}
	if out := r.expect(200, "GET", "/api/v1/events?before=1", ""); strings.TrimSpace(out) != "[]" {
		t.Error(out)
	}
	r.expect(400, "GET", "/api/v1/events?before=x", "")
	r.expect(400, "GET", "/api/v1/events?news=x", "")
	r.expect(400, "GET", "/api/v1/events?group=x", "")
	if out := r.expect(200, "GET", "/api/v1/events?news=true&group=sites", ""); strings.TrimSpace(out) != "[]" {
		t.Error(out)
	}
}
