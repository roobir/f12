package syslog

import (
	"testing"

	"github.com/roobir/f12/internal/access"
)

func TestOnlyOneMessageForEachListedVisitor(t *testing.T) {
	got := onePerVisitor([]access.Request{{Client: "192.0.2.9", Host: "x.test"}, {Client: "192.0.2.1", Host: "x.test", Listed: "s", Path: "/first"},
		{Client: "192.0.2.1", Host: "x.test", Listed: "s"}, {Client: "192.0.2.1", Host: "y.test", Listed: "t"}})
	if len(got) != 2 || got[0].Path != "/first" || got[1].Host != "y.test" {
		t.Errorf("%+v", got)
	}
}
