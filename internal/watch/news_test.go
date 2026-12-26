package watch

// Which changes become news, and that nothing is told twice.

import (
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/store/storetest"
	"github.com/roobir/f12/internal/update"
)

func openStore(t *testing.T) *store.Store {
	t.Helper()
	box, err := secrets.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	return storetest.Open(t, t.TempDir(), box)
}

func told(t *testing.T, st *store.Store) string {
	t.Helper()
	all, err := st.Incidents(t.Context(), 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, i := range all {
		if i.Severity != store.Info || i.Ended == 0 || i.Message == "" {
			t.Errorf("not news: %+v", i)
		}
		out = append([]string{i.Code}, out...)
	}
	return strings.Join(out, " ")
}

func host(id string, here bool, change func(*hosts.View)) hosts.View {
	h := hosts.View{Host: store.Host{ID: id, Name: id, Version: "0.1.2"}, Online: true, Started: 5, Shared: &link.Shared{Address: "192.0.2.9", Here: here}}
	if change != nil {
		change(&h)
	}
	return h
}

func TestWhatIsNews(t *testing.T) {
	st := openStore(t)
	d := &Diary{Store: st, active: map[string]string{}}
	site := func(mode string) *model.Config {
		return &model.Config{Sites: []model.Site{{ID: "s", Name: "photos", Kind: model.KindHTTP, WAF: model.SiteWAF{Mode: mode}}}}
	}
	first := picture{settings: &store.Snapshot{Seq: 1, Config: site(model.WAFLearn)}, rules: store.RuleState{Active: "1"},
		hosts: []hosts.View{host("a", true, nil), host("b", false, nil)}, certs: []store.Certificate{{ID: "c", NotAfter: 1}, {ID: "p"}},
		launcher: &launcher.Status{Running: "0.1.2", OnTrial: true}}
	d.started(t.Context(), &first)
	d.compare(t.Context(), &first, &first)
	if got := told(t, st); got != "F12_STARTED HOST_HOLDS_ADDRESS" {
		t.Fatal(got)
	}
	steps := []struct {
		want   string
		change func(p *picture)
	}{
		{"", func(p *picture) { p.hosts = []hosts.View{host("a", true, nil), host("b", true, nil)} }}, // for a moment, both have it
		{"HOST_ACTIVE", func(p *picture) { p.hosts = []hosts.View{host("a", false, nil), host("b", true, nil)} }},
		{"HOST_OUT_OF_SERVICE HOST_RESTARTED", func(p *picture) {
			p.hosts = []hosts.View{host("a", false, func(h *hosts.View) { h.Standby, h.Started = true, 9 }), host("b", true, nil)}
		}},
		{"HOST_BACK_IN_SERVICE HOST_UPDATED", func(p *picture) {
			p.hosts = []hosts.View{host("a", false, func(h *hosts.View) { h.Started, h.Version = 12, "0.1.3" }), host("b", true, nil)}
		}},
		{"SETTINGS_PUBLISHED SITE_FILTER_CHANGED", func(p *picture) {
			p.settings = &store.Snapshot{Seq: 2, Author: "anna", Config: site(model.WAFBlock)}
		}},
		{"CERT_RENEWED CERT_ADDED", func(p *picture) { p.certs = []store.Certificate{{ID: "c", NotAfter: 2}, {ID: "p", NotAfter: 3}} }},
		{"CERT_DELETED", func(p *picture) { p.certs = p.certs[:1] }},
		{"RULES_ON_TRIAL", func(p *picture) { p.rules.Staged = "2" }},
		{"RULES_IN_USE", func(p *picture) { p.rules = store.RuleState{Active: "2"} }},
		{"CROWDSEC_ON", func(p *picture) { p.crowdsec = true }},
		{"F12_UPDATE_KEPT", func(p *picture) { p.launcher = &launcher.Status{Running: "0.1.2"} }},
	}
	all, now := told(t, st), first
	for _, s := range steps {
		next := now
		s.change(&next)
		d.compare(t.Context(), &now, &next)
		now = next
		all = strings.TrimSpace(all + " " + s.want)
		if got := told(t, st); got != all {
			t.Fatalf("after %q:\n%s", s.want, got)
		}
	}
}

func TestANewVersionIsToldOnce(t *testing.T) {
	st := openStore(t)
	d := &Diary{Store: st}
	for _, o := range []update.Offer{{}, {Install: "0.1.3"}, {Install: "0.1.3", Image: "0.2.0"}, {Image: "0.2.0", Security: true}} {
		d.NewVersion(t.Context(), &o)
	}
	last, err := st.LastNews(t.Context(), NewVersion)
	if got := told(t, st); got != "F12_NEW_VERSION F12_NEW_VERSION" || err != nil || !strings.Contains(last.Message, "0.2.0 is available, and closes") {
		t.Error(got, last, err)
	}
}

func TestAfterAStart(t *testing.T) {
	st := openStore(t)
	st.AddNews(t.Context(), store.Incident{Code: Started, Name: "0.0.1", Message: "x"})
	st.AddNews(t.Context(), store.Incident{Code: HostActive, Object: "a", Message: "a took over 192.0.2.9"})
	undone := &launcher.Status{Alert: &launcher.Alert{Version: "9.9.9", Instead: release.Current, Reason: "it did not start", At: time.Now().Add(-time.Minute)}}
	for range 2 { // the second start tells neither the update nor the undone one again
		d := &Diary{Store: st, active: map[string]string{}}
		d.started(t.Context(), &picture{launcher: undone, hosts: []hosts.View{host("a", true, nil)}})
	}
	if got := told(t, st); got != "F12_STARTED HOST_ACTIVE F12_UPDATED F12_UPDATE_UNDONE F12_STARTED" {
		t.Error(got)
	}
	d := &Diary{Store: st, active: map[string]string{}}
	d.roles(t.Context(), []hosts.View{host("b", true, nil)}) // it moved while F12 was away
	if got := told(t, st); !strings.HasSuffix(got, "F12_STARTED HOST_ACTIVE") {
		t.Error(got)
	}
}
