package agent

// An agent's identity: joining, renewing, being removed and expiring.

import (
	"bytes"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/store/storetest"
	"github.com/roobir/f12/internal/xds"
)

type rig struct {
	*testing.T
	store *store.Store
	fleet *hosts.Service
	addr  string
	code  string
	agent *Agent
}

func newRig(t *testing.T) *rig {
	t.Parallel()
	box, err := secrets.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	st := storetest.Open(t, t.TempDir(), box)
	fleet, err := hosts.New(t.Context(), st)
	if err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: fleet.Handler()}
	go server.Serve(tls.NewListener(l, fleet.TLS()))
	t.Cleanup(func() { server.Close(); st.Close() })
	r := &rig{T: t, store: st, fleet: fleet, addr: l.Addr().String()}
	r.invite("edge")
	r.agent = r.start(t.TempDir())
	return r
}

func (r *rig) start(dir string) *Agent {
	r.Helper()
	a, err := New(Options{DataDir: dir, Node: "local", Version: "0.1.0", Code: func() (string, error) {
		if r.code == "" {
			return "", os.ErrNotExist
		}
		return r.code, nil
	}}, xds.New())
	if err != nil {
		r.Fatal(err)
	}
	return a
}

func (r *rig) invite(name string) {
	r.Helper()
	code, _, err := hosts.Invite(r.Context(), r.store, hosts.Invitation{Name: name, Group: "default", Address: r.addr, WorksFor: time.Minute})
	if err != nil {
		r.Fatal(err)
	}
	r.code = code
}

func TestIdentityLastsAndRenews(t *testing.T) {
	r := newRig(t)
	if err := r.agent.connect(t.Context()); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(r.agent.opt.DataDir, IdentityFile))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("identity file: %v %v", info, err)
	}
	r.code = "" // a restart must not need it again
	a := r.start(r.agent.opt.DataDir)
	first := a.id.pair.Leaf
	var c atomic.Pointer[client]
	c.Store(a.id.client())
	if err := a.renew(t.Context(), &c); err != nil {
		t.Fatal(err)
	}
	again := r.start(a.opt.DataDir).id.pair.Leaf
	if again.SerialNumber.Cmp(first.SerialNumber) == 0 || again.Subject.CommonName != first.Subject.CommonName || bytes.Equal(again.RawSubjectPublicKeyInfo, first.RawSubjectPublicKeyInfo) {
		t.Error("renewal must give a new key and certificate for the same host")
	}
	if err := a.renew(t.Context(), &c); err != nil {
		t.Errorf("the renewed certificate does not work: %v", err)
	}
}

func TestRemovedHostNeedsAnotherCode(t *testing.T) {
	r := newRig(t)
	if err := r.agent.connect(t.Context()); err != nil {
		t.Fatal(err)
	}
	list, _ := r.fleet.List(t.Context())
	if _, err := r.fleet.Remove(t.Context(), list[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := r.agent.connect(t.Context()); !errors.Is(err, errShutOut) {
		t.Fatalf("with the used code: %v", err)
	}
	r.invite("edge")
	if err := r.agent.connect(t.Context()); err != nil {
		t.Fatalf("with a new code: %v", err)
	}
	if list, _ := r.fleet.List(t.Context()); len(list) != 1 {
		t.Errorf("hosts: %+v", list)
	}
}

func TestExpiredWhileRunning(t *testing.T) {
	r := newRig(t)
	if err := r.agent.connect(t.Context()); err != nil {
		t.Fatal(err)
	}
	r.agent.id.pair.Leaf.NotAfter = time.Now().Add(-time.Hour)
	if err := r.agent.stay(t.Context()); !errors.Is(err, errExpired) {
		t.Errorf("a connection with an expired certificate: %v", err)
	}
	r.invite("edge-again")
	if err := r.agent.connect(t.Context()); err != nil || r.agent.id.expired() {
		t.Errorf("joining again with a new code: %v", err)
	}
}
