package e2e

// What "f12 sites" prints, which f12-lxc.sh compares before and after it changed a container.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/roobir/f12/internal/app"
)

func TestSites(t *testing.T) {
	r := start(t)
	backend := httptest.NewServer(http.HandlerFunc(hello))
	t.Cleanup(backend.Close)
	r.put("pools", "p", pool("p", member(t, backend)))
	r.put("sites", "a", site("a", "a.test", "p"))
	down := site("b", "*.b.test", "p")
	down.MaintenanceOn = true
	r.put("sites", "b", down)
	r.commit()
	var out bytes.Buffer
	c := app.Config{Mode: app.ModeAIO, RunDir: r.dir, Bind: "0.0.0.0", HTTPPort: r.http, HTTPSPort: r.https}
	if err := app.Sites(t.Context(), c, &out); err != nil || out.String() != "503 *.b.test\n200 a.test\n" {
		t.Errorf("%v\n%s", err, &out)
	}
	c.RunDir = t.TempDir()
	if err := app.Sites(t.Context(), c, &out); err == nil {
		t.Error("no proxy, but no error")
	}
	c.Mode = app.ModeControl
	if err := app.Sites(t.Context(), c, &out); err != nil {
		t.Errorf("a host without a proxy: %v", err)
	}
}
