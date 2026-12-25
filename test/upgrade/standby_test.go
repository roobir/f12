package upgrade

// Two control hosts on one PostgreSQL database.

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestControlHostsTakeOver(t *testing.T) {
	p := startPair(t)
	first, _ := p.active()
	unused := p.name
	p.name = first // whose log has the code
	p.setUp()
	p.name = unused
	p.addSite("app.test")
	base := strings.TrimSuffix(p.shared, "-control")
	code := p.docker("exec", first, "f12", "node", "token", "create", "-name", "edge", "-address", p.shared)
	p.place(base+"-edge", os.Getenv("F12_DATA_IMAGE"), "-e", "F12_JOIN_CODE="+code[strings.LastIndex(code, "\n")+1:])
	p.public = base + "-edge:8443"
	p.hostsAre("edge=current")
	p.siteWorks("app.test")
	for _, name := range p.names {
		p.eventually(name+" to be healthy", func() bool { return p.docker("inspect", "-f", "{{.State.Health.Status}}", name) == "healthy" })
	}

	stop := p.load("app.test")
	t.Log("the active host dies while it publishes")
	p.changesUntil(func() { p.docker("kill", first) })
	second, took := p.active()
	if second != p.other(first) {
		t.Fatalf("%s is active", second)
	}
	t.Logf("%s took over after %s", second, took)
	p.must("POST", "publish", map[string]string{"comment": "after"}) // the same session still works
	p.hostsAre("edge=current")

	t.Log("the active host stops in an orderly way")
	p.docker("start", first)
	time.Sleep(4 * time.Second)
	p.docker("stop", "-t", "40", second)
	if name, took := p.active(); name != first || took > 6*time.Second {
		t.Errorf("%s took over after %s", name, took)
	}
	p.hostsAre("edge=current")

	t.Log("the database is away for longer than a lease")
	p.docker("start", second)
	p.docker("pause", base+"-db") // connections hang, which is worse than a refusal
	time.Sleep(18 * time.Second)
	p.docker("unpause", base+"-db")
	name, took := p.active()
	t.Logf("%s was active %s after the database came back", name, took)
	p.hostsAre("edge=current")
	stop()
	p.versionsAreInOrder()
}
