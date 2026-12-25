package upgrade

// Two control hosts and their database, for tests.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

type pair struct {
	*rig
	names    [2]string
	shared   string   // the name that leads to whichever is active
	settings []string // of both
}

// startPair runs PostgreSQL and two control hosts that share a name in DNS.
func startPair(t *testing.T) *pair {
	p := newPair(t)
	p.startControl()
	return p
}

// newPair only starts PostgreSQL, and an all-in-one F12.
func newPair(t *testing.T, extra ...string) *pair {
	control, server := os.Getenv("F12_CONTROL_IMAGE"), os.Getenv("F12_POSTGRES_IMAGE")
	if control == "" || server == "" {
		t.Skip("F12_CONTROL_IMAGE and F12_POSTGRES_IMAGE are not set")
	}
	base := strings.ToLower("f12-" + t.Name())
	r := start(t, extra...)
	r.docker("run", "-d", "--name", base+"-db", "--network", os.Getenv("F12_NETWORK"), "-e", "POSTGRES_USER=f12", "-e", "POSTGRES_PASSWORD="+password, server)
	t.Cleanup(func() { r.docker("rm", "-f", "-v", base+"-db") })
	return &pair{r, [2]string{base + "-a", base + "-b"}, base + "-control", []string{"-e", "F12_ENCRYPTION_KEY=" + strings.Repeat("A", 43) + "=",
		"-e", "F12_DATABASE_URL=postgres://f12@" + base + "-db/f12?sslmode=disable", "-e", "F12_DATABASE_PASSWORD=" + password}}
}

func (p *pair) startControl() {
	p.t.Helper()
	for _, name := range p.names {
		p.place(name, os.Getenv("F12_CONTROL_IMAGE"), append([]string{"--network-alias", p.shared, "-e", "F12_NAME=" + name}, p.settings...)...)
	}
}

// active waits for one of the hosts to serve the administration.
func (p *pair) active() (name string, took time.Duration) {
	p.t.Helper()
	defer func() { p.admin = p.shared + ":8181" }()
	began := time.Now()
	p.eventually("an active control host", func() bool {
		for _, n := range p.names { // by address: outside of Docker, the name of a stopped container may lead anywhere
			address := p.docker("inspect", "-f", "{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}", n)
			if p.admin = address + ":8181"; address == "" || address == "invalid IP" {
				continue
			}
			if p.call("GET", "setup", nil, nil) == nil {
				name = n
				return true
			}
		}
		return false
	})
	return name, time.Since(began).Round(100 * time.Millisecond)
}

func (p *pair) other(name string) string {
	if name == p.names[0] {
		return p.names[1]
	}
	return p.names[0]
}

// changesUntil publishes one change after the other and calls stop in the middle of it.
func (p *pair) changesUntil(stop func()) {
	p.t.Helper()
	const enough = 5
	n := 0
	for i := 0; ; i++ {
		if i == enough {
			go func() { time.Sleep(20 * time.Millisecond); stop() }()
		}
		if err := p.publishChange(i); err != nil {
			if i < enough {
				p.t.Fatal(err)
			}
			p.t.Logf("%d changes, then: %.80s", n, err)
			return
		}
		n++
	}
}

func (p *pair) publishChange(i int) error {
	var draft []store.Object
	if err := p.call("GET", "draft", nil, &draft); err != nil {
		return err
	}
	for _, o := range draft {
		if o.Kind != "pools" {
			continue
		}
		var pool model.Pool
		if err := json.Unmarshal(o.Body, &pool); err != nil {
			return err
		}
		pool.Members[0].Weight = i%50 + 2
		if err := p.call("PUT", "draft", []any{map[string]any{"kind": o.Kind, "id": o.ID, "version": o.Version, "body": pool}}, nil); err != nil {
			return err
		}
	}
	return p.call("POST", "publish", map[string]string{"comment": "change"}, nil)
}

// versionsAreInOrder checks that no change was made twice or lost its place.
func (p *pair) versionsAreInOrder() {
	p.t.Helper()
	var list []store.Snapshot
	if err := p.call("GET", "snapshots", nil, &list); err != nil {
		p.t.Fatal(err)
	}
	for i := 1; i < len(list); i++ {
		if list[i-1].Seq <= list[i].Seq || list[i-1].SHA256 == list[i].SHA256 {
			p.t.Errorf("versions %d and %d: %s %s", list[i-1].Seq, list[i].Seq, list[i-1].SHA256, list[i].SHA256)
		}
	}
	p.t.Logf("%d versions", len(list))
}
