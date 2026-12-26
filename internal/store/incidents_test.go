package store

// How problems begin, end and are forgotten.

import (
	"errors"
	"testing"
	"time"
)

func TestIncidents(t *testing.T) {
	s := open(t, t.TempDir())
	first, err := s.StartIncident(t.Context(), Incident{Code: "SITE_DOWN", Severity: "critical", Object: "s", Started: 100})
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.StartIncident(t.Context(), Incident{Code: "DISK_LOW", Started: 200})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.EndIncident(t.Context(), first, 150); err != nil {
		t.Fatal(err)
	}
	if now, err := s.OpenIncidents(t.Context()); err != nil || len(now) != 1 || now[0].ID != second {
		t.Errorf("%+v %v", now, err)
	}
	if all, err := s.Incidents(t.Context(), 0, 10); err != nil || len(all) != 2 || all[1].Ended != 150 {
		t.Errorf("%+v %v", all, err)
	}
	if older, err := s.Incidents(t.Context(), second, 10); err != nil || len(older) != 1 || older[0].ID != first {
		t.Errorf("%+v %v", older, err)
	}
	if _, err := s.StartIncident(t.Context(), Incident{Code: "X", Started: 300}); err != nil {
		t.Fatal(err)
	}
	if all, err := s.Incidents(t.Context(), 0, 10); err != nil || len(all) != 2 {
		t.Errorf("one that ended long ago has to go: %+v %v", all, err)
	}
	if err := s.CanSave(t.Context()); err != nil {
		t.Error(err)
	}
}

func TestNewsDoesNotPushOutProblems(t *testing.T) {
	s := open(t, t.TempDir())
	now := time.Now().Unix()
	problem, err := s.StartIncident(t.Context(), Incident{Code: "SITE_DOWN", Severity: "critical", Kind: "sites", Started: now, Ended: now})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"1", "2", "3", "4"} {
		s.AddNews(t.Context(), Incident{Code: "HOST_ACTIVE", Kind: "hosts", Name: name})
	}
	if err := s.tx(t.Context(), func(tx *txn) error { return forget(t.Context(), tx, true, 2) }); err != nil {
		t.Fatal(err)
	}
	names := func(f IncidentFilter) (out string) {
		f.Limit = 10
		found, err := s.FindIncidents(t.Context(), f)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range found {
			out += i.Code[:4] + i.Name + " "
		}
		return out
	}
	yes, no := true, false
	for want, f := range map[string]IncidentFilter{"HOST4 HOST3 SITE ": {}, "HOST4 HOST3 ": {News: &yes}, "SITE ": {News: &no}, "": {News: &no, Group: "hosts"}} {
		if got := names(f); got != want {
			t.Errorf("%+v: %q instead of %q", f, got, want)
		}
	}
	if got := names(IncidentFilter{Group: "sites"}); got != "SITE " {
		t.Errorf("a group: %q", got)
	}
	if _, err := s.FindIncidents(t.Context(), IncidentFilter{Group: "x"}); !errors.Is(err, ErrNoGroup) {
		t.Error(err)
	}
	if last, err := s.LastNews(t.Context(), "X", "HOST_ACTIVE", "SITE_DOWN"); err != nil || last.Name != "4" || last.ID == problem {
		t.Errorf("%+v %v", last, err)
	}
	if _, err := s.LastNews(t.Context(), "X"); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
}
