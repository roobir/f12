package hosts

import (
	"testing"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/model"
)

func TestHostsAreAskedOnlyWhileSomeoneLooks(t *testing.T) {
	p := newPair(t)
	if reply := p.report(p.a, link.Report{EngineUp: true}); len(reply.Check) > 0 {
		t.Errorf("asked for %v without a reason", reply.Check)
	}
	names := map[string][]string{model.DefaultGroup: {"git.test"}}
	if got := p.service.Check(names); len(got) == 0 || len(got[0].Names) != 0 {
		t.Errorf("an answer before the question: %+v", got)
	}
	if reply := p.report(p.a, link.Report{EngineUp: true}); len(reply.Check) != 1 || reply.Check[0] != "git.test" {
		t.Fatalf("asked for %v", reply.Check)
	}
	p.report(p.a, link.Report{EngineUp: true, Served: map[string]string{"git.test": "AB", "other.test": "CD"}})
	for _, x := range p.service.Check(names) {
		if x.Host == "a" && (len(x.Names) != 1 || x.Names["git.test"] != "AB") {
			t.Errorf("%+v", x)
		}
	}
	if got := p.service.Check(map[string][]string{"dmz": {"git.test"}}); len(got) > 0 {
		t.Errorf("hosts of another group were asked: %+v", got)
	}
}
