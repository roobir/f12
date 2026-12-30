package store

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/waf/attack"
)

// filled returns a directory with a database that has something in every table.
func filled(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	s, err := Open(t.Context(), dir, box(t, 'a'))
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	must := func(errs ...error) {
		t.Helper()
		if err := errors.Join(errs...); err != nil {
			t.Fatal(err)
		}
	}
	must(s.Put(ctx, object("pools", "p", 0, web)))
	addUser(t, s, "anna", RoleAdmin)
	addUser(t, s, "ben", "reader")
	must(s.EnableSecondFactor(ctx, "anna", SecondFactor{Secret: []byte("secret"), Step: 7, Recovery: []string{"r1", "r2"}}, ""),
		s.AddSession(ctx, "session", "anna", time.Now().Add(time.Hour)),
		s.SaveIssued(ctx, Certificate{ID: "c", Names: []string{"a.test"}, Source: SourceACME, Status: CertReady, Chain: "chain"}, []byte("key")),
		s.PutJoinCode(ctx, JoinCode{Name: "edge", Hash: "h", Group: "g", Automatic: true, ExpiresAt: time.Now().Add(time.Hour).Unix()}),
		s.Join(ctx, "h", &Host{ID: "1", Version: "0.1.0"}),
		s.PutJoinCode(ctx, JoinCode{Name: "next", Hash: "n", Group: "g", ExpiresAt: time.Now().Add(time.Hour).Unix()}),
		s.AddRulepack(ctx, Rulepack{Version: "1", Digest: "d", Source: RulesFromImage}, []byte{0, 1, 255}),
		s.AddRulepack(ctx, Rulepack{Version: "2", Digest: "e", Source: RulesFromFeed}, []byte("two")),
		s.SetRuleState(ctx, RuleState{Active: "1", Staged: "2", Accepted: []int{5}}),
		s.SetStandby(ctx, "local", true),
		s.Audit(ctx, "anna", "192.0.2.1", "typed \x00", "bytes \xff that are no text"))
	for i := range 250 { // more than one batch
		must(s.Audit(ctx, "anna", "", "did", strings.Repeat("x", i)))
	}
	_, err = s.ExternalUser(ctx, "https://idp.test", "42", RoleAdmin, "carl")
	must(err)
	over, err := s.StartIncident(ctx, Incident{Code: "SITE_DOWN", Severity: "critical", Kind: "site", Object: "s", Name: "s", Message: "down", Started: 1})
	must(err, s.EndIncident(ctx, over, time.Now().Unix()))
	_, err = s.StartIncident(ctx, Incident{Code: "DISK_LOW", Severity: "warning", Message: "full", Started: 2})
	must(err)
	for i := range 3 {
		c, err := s.Draft(ctx)
		must(err)
		c.Pools[0].Members[0].Weight = i + 2
		_, err = s.Commit(ctx, c, "anna", "change")
		must(err)
	}
	must(s.AddAttacks(ctx, "", []attack.Event{{At: time.Now().UnixMilli(), Site: "s", Request: "q", Path: "/\x00"}, {At: time.Now().UnixMilli(), Site: "s", Request: "q2", Trial: "2"}}),
		s.SaveFigures(ctx, []FigureRow{{Step: 60, At: 60, Figures: `{"requests":2}`}, {Step: 60, Subject: "site/s", At: 120, Figures: `{"requests":1.5}`}}),
		s.AddListed(ctx, []Listed{{Site: "s", Client: "192.0.2.1", Blocked: 1, Last: time.Now().UnixMilli(), Requests: []ListedRequest{{Path: "/\x00"}}}}), s.Close())
	return dir
}
