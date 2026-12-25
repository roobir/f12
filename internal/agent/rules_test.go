package agent

// Rule packs on their way to this host.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/compile"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/store"
)

func publish(r *rig, version, rule string) rulepack.Ref {
	r.Helper()
	dir := r.TempDir()
	if err := errors.Join(os.Mkdir(filepath.Join(dir, "rules"), 0o700), os.WriteFile(filepath.Join(dir, "rules", "A.conf"), []byte(rule), 0o600)); err != nil {
		r.Fatal(err)
	}
	p, err := rulepack.FromDir(dir, rulepack.Manifest{Version: version})
	if err != nil {
		r.Fatal(err)
	}
	archive, err := p.Archive()
	if err != nil {
		r.Fatal(err)
	}
	if err := r.store.AddRulepack(r.Context(), store.Rulepack{Version: version, Digest: p.Ref().Digest}, archive); err != nil {
		r.Fatal(err)
	}
	return p.Ref()
}

func TestRulesComeFromTheControlHost(t *testing.T) {
	r := newRig(t)
	if err := r.agent.connect(t.Context()); err != nil {
		t.Fatal(err)
	}
	c, root, ref := r.agent.id.client(), t.TempDir(), publish(r, "4.26.0", "SecAction \"id:1\"")
	defer c.http.CloseIdleConnections()
	bringTo := func(ref rulepack.Ref) (bool, error) { return bring(t.Context(), root, []rulepack.Ref{ref}, c.rules) }
	if _, err := bringTo(ref); err != nil {
		t.Fatal(err)
	}
	got, err := rulepack.Find(root, ref)
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(os.Chmod(got.Paths()[0], 0o600), os.WriteFile(got.Paths()[0], []byte("SecRuleEngine Off"), 0o600)); err != nil {
		t.Fatal(err)
	}
	if _, err := bringTo(ref); err != nil {
		t.Errorf("damaged rules were not replaced: %v", err)
	}
	if _, err := rulepack.Find(root, ref); err != nil {
		t.Error(err)
	}
	if lost, err := bringTo(rulepack.Ref{Version: "4.27.0"}); !lost || err == nil {
		t.Errorf("rules that are not there yet: %v %v", lost, err)
	}
	other := publish(r, "4.28.0", "SecAction \"id:2\"")
	other.Digest = ref.Digest
	if lost, err := bringTo(other); lost || err == nil {
		t.Errorf("other rules than the settings name: %v %v", lost, err)
	}
}

// A corrupt pack must never reach Envoy, and the host has to say so.
func TestCorruptRulesAreRejected(t *testing.T) {
	p := newProxy(nil, "local", t.TempDir(), nil) // without a connection, any push would panic
	running := &settings{out: &compile.Output{}}
	p.good = running
	body, err := (&compile.Output{Rules: []rulepack.Ref{{Version: "4.26.0", Digest: "x"}}}).Marshal(nil)
	if err != nil {
		t.Fatal(err)
	}
	corrupt := func(context.Context, string) ([]byte, error) { return []byte("not a pack"), nil }
	if err := p.apply(t.Context(), "v2", body, corrupt); err != nil {
		t.Fatal(err)
	}
	if r := p.report(); r.Config != "v2" || !strings.Contains(r.Problem, "4.26.0") || p.good != running {
		t.Errorf("report %+v", r)
	}
	away := func(context.Context, string) ([]byte, error) { return nil, errors.New("no route") }
	if err := p.apply(t.Context(), "v3", body, away); err == nil || p.received() != "v2" {
		t.Errorf("settings whose rules could not be fetched must be asked for again: %v, %q", err, p.received())
	}
}
