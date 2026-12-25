package upgrade

// The attack filter as it comes in the images: its module, its rules and its reports.

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/rules"
	"github.com/roobir/f12/internal/store"
)

// protect switches the attack filter on for the site that addSite made.
func (r *rig) protect() {
	r.t.Helper()
	var draft []store.Object
	if err := r.call("GET", "draft", nil, &draft); err != nil {
		r.t.Fatal(err)
	}
	for _, o := range draft {
		if o.Kind != "sites" {
			continue
		}
		var site map[string]any
		if err := json.Unmarshal(o.Body, &site); err != nil {
			r.t.Fatal(err)
		}
		site["waf"] = map[string]string{"mode": "block"}
		r.must("PUT", "draft", []any{map[string]any{"kind": o.Kind, "id": o.ID, "version": o.Version, "body": site}})
	}
	r.must("POST", "publish", map[string]string{"comment": "protect"})
}

// attacksAreBlocked sends an attack beside a password, which must not turn up anywhere.
func (r *rig) attacksAreBlocked(host, node string) {
	r.t.Helper()
	const secret = "correct-horse-1 union select"
	r.eventually("the attack to be blocked", func() bool {
		res, err := r.visitor().PostForm("https://"+host+"/find", url.Values{"q": {"<script>alert(1)</script>"}, "password": {secret + " 1,2 from users--"}})
		if err != nil {
			return false
		}
		defer res.Body.Close()
		_, _ = io.Copy(io.Discard, res.Body)
		return res.StatusCode == http.StatusForbidden
	})
	var found []store.Attack
	r.eventually("the report", func() bool { return r.call("GET", "attacks?site=s&blocked=true", nil, &found) == nil && len(found) > 0 })
	if found[0].Node != node || found[0].Path != "/find" || len(found[0].Rules) == 0 {
		r.t.Errorf("the report: %+v", found[0])
	}
	raw, _ := json.Marshal(found)
	for where, text := range map[string]string{"the report": string(raw), "the log": r.docker("logs", r.name)} {
		if strings.Contains(text, "correct-horse-1") {
			r.t.Errorf("%s shows a password", where)
		}
	}
	if err := fetch(r.visitor(), host); err != nil {
		r.t.Errorf("an ordinary request: %v", err)
	}
}

func TestAttackFilterInTheImage(t *testing.T) {
	r := start(t)
	r.setUp()
	r.addSite("app.test")
	r.siteWorks("app.test")
	if s := r.status(); s == nil || !s.AttackFilter {
		t.Fatalf("the image has no attack filter: %+v", s)
	}
	r.protect()
	r.attacksAreBlocked("app.test", "")
}

// newRulesWork gets signed rules from the release list. They block only the word zebra, so an attack
// that passes shows that nothing else protects any more.
func (r *rig) newRulesWork(host string) {
	r.t.Helper()
	const version = "4.99.0"
	r.publishRelease("rules-" + version)
	answer := func(q string) (status int) {
		res, err := r.visitor().Get("https://" + host + "/?q=" + url.QueryEscape(q))
		if err != nil {
			return 0
		}
		defer res.Body.Close()
		return res.StatusCode
	}
	was := r.rules().Active.Version
	r.must("POST", "rules/offer/"+version, nil)
	r.eventually("both packs to be in use", func() bool { return answer("zebra") == 200 && answer("<script>") == 403 })
	r.eventually("a finding", func() bool { s := r.rules(); return s.Staged != nil && s.Staged.Findings > 0 })
	r.must("POST", "rules/pack/"+version+"/use", map[string][]int{"gone": {}})
	r.eventually("the new rules to protect", func() bool { return answer("zebra") == 403 && answer("<script>") == 200 })
	r.must("POST", "rules/pack/"+was+"/use", map[string][]int{"gone": {}})
	r.eventually("the old rules to protect", func() bool { return answer("zebra") == 200 && answer("<script>") == 403 })
}

func (r *rig) rules() (out rules.Status) {
	r.t.Helper()
	if err := r.call("GET", "rules", nil, &out); err != nil {
		r.t.Fatal(err)
	}
	return out
}
