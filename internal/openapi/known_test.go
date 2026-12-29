package openapi

import (
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/waf"
)

func TestKnown(t *testing.T) {
	c := &model.Config{Endpoints: Known()}
	if p := c.EndpointProblems(); p != nil {
		t.Error(p)
	}
	for _, a := range model.BuiltInApps() {
		if l := c.EndpointList(a.ID); l == nil || len(l.Endpoints) < 4 {
			t.Errorf("there is no list for %s", a.Name)
		}
	}
	// The most specific path decides about methods, so a line for a form must not close its page.
	for _, l := range Known() {
		for _, e := range l.Endpoints {
			if path := waf.Example(e); waf.Choose(&l, path, "GET") < 0 {
				t.Errorf("%s: nobody can open %s", l.Name, path)
			}
		}
	}
	if len(Known()) != len(model.BuiltInApps()) {
		t.Error("a list belongs to no app")
	}
}
