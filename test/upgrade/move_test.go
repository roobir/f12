package upgrade

// From one container with SQLite to two control hosts with PostgreSQL.

import (
	"os"
	"strings"
	"testing"
)

func TestMoveToPostgreSQL(t *testing.T) {
	volume := strings.ToLower("f12-" + t.Name() + "-data")
	t.Cleanup(func() { dockerQuiet("volume", "rm", "-f", volume) }) // runs last, after the containers are gone
	p := newPair(t, "-v", volume+":/data", "-e", "F12_ENCRYPTION_KEY="+strings.Repeat("A", 43)+"=")
	p.setUp()
	p.addSite("app.test")
	p.siteWorks("app.test")
	migrate := func(arguments ...string) (string, error) {
		args := append([]string{"run", "--rm", "--read-only", "--tmpfs", "/run/f12:mode=0700,uid=65532,gid=65532", "--network", os.Getenv("F12_NETWORK"),
			"-v", volume + ":/data", "--entrypoint", "f12"}, p.settings...)
		return dockerOutput(append(append(args, os.Getenv("F12_CONTROL_IMAGE"), "migrate", "db"), arguments...)...)
	}
	if out, err := migrate(); err == nil || !strings.Contains(out, "another F12 is using") {
		t.Fatalf("beside a running F12: %v %s", err, out)
	}
	p.docker("stop", "-t", "40", p.name)
	p.eventually("the database", func() bool {
		out, err := migrate("-check")
		return err == nil && strings.Contains(out, "only a check")
	})
	out, err := migrate()
	if err != nil {
		t.Fatalf("%v %s", err, out)
	}
	t.Log(out)

	p.startControl()
	p.active()
	p.must("POST", "session", map[string]string{"name": "admin", "password": password})
	edge := strings.TrimSuffix(p.shared, "-control") + "-edge"
	var code struct{ Code string }
	if err := p.call("POST", "hosts", map[string]string{"name": "edge", "group": "default", "address": p.shared}, &code); err != nil {
		t.Fatal(err)
	}
	p.place(edge, os.Getenv("F12_DATA_IMAGE"), "-e", "F12_JOIN_CODE="+code.Code)
	p.public = edge + ":8443"
	p.siteWorks("app.test") // the site that was published before the move

	p.docker("start", p.name)
	p.eventually("the old installation to refuse", func() bool { return strings.Contains(p.docker("logs", p.name), "this installation moved to") })
}
