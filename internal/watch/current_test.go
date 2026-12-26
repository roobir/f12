package watch

// A host that is back must not be reported as lost while the log still waits.

import (
	"testing"

	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/store"
)

func TestHostThatIsBackIsNoProblem(t *testing.T) {
	open := func() []store.Incident {
		return []store.Incident{{Code: HostLost, Object: "a"}, {Code: HostFailed, Object: "b"}, {Code: SiteDown, Object: "s"}}
	}
	back := hosts.View{ID: "a", Online: true, EngineUp: true}
	if left := without(open(), []hosts.View{back, {ID: "b", Online: true}}); len(left) != 2 || left[0].Code != HostFailed || left[1].Code != SiteDown {
		t.Errorf("only the host that is back is fine: %+v", left)
	}
	if left := without(open(), []hosts.View{{ID: "a"}, {ID: "b", Online: true}}); len(left) != 3 {
		t.Errorf("a host that is away stays a problem: %+v", left)
	}
}
