package store

// How problems begin, end and are forgotten.

import "testing"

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
