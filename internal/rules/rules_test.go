package rules

// The life of a pack: trial, use and back.

import (
	"crypto/ed25519"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/roobir/f12/internal/feed"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/waf/attack"
)

func TestTrialUseAndBack(t *testing.T) {
	r := newRig(t)
	r.uses("4.25.3", "")
	_, err := r.Add(t.Context(), r.signed("4.26.0"))
	r.must(err)
	r.uses("4.25.3", "4.26.0")
	r.must(r.finish(t.Context(), time.Now().Add(Trial-time.Hour)))
	r.uses("4.25.3", "4.26.0")
	r.restart("4.25.3") // nothing is lost
	r.uses("4.25.3", "4.26.0")
	r.must(r.finish(t.Context(), time.Now().Add(Trial+time.Hour)))
	r.uses("4.26.0", "")
	r.must(r.Enforce(t.Context(), "4.25.3", nil))
	r.uses("4.25.3", "")
	r.must(r.Stage(t.Context(), "4.26.0"))
	r.must(r.Discard(t.Context()))
	r.uses("4.25.3", "")
	if left, _ := os.ReadDir(r.Dir); len(left) != 1 {
		t.Errorf("%d packs on the disk", len(left))
	}
}

func TestWhatIsRefused(t *testing.T) {
	r := newRig(t)
	add := func(archive []byte) error { _, err := r.Add(t.Context(), archive); return err }
	r.refused("older rules", add(r.signed("4.24.0")))
	r.refused("the same rules", add(r.signed("4.25.3")))
	r.refused("a damaged file", add(r.signed("4.26.0")[:100]))
	r.refused("no trial to end", r.Discard(t.Context()))
	mine := r.key
	_, r.key, _ = ed25519.GenerateKey(nil)
	r.refused("a stranger's rules", add(r.signed("4.26.0")))
	r.key = mine
	r.proxies.refuse = errors.New("a host refuses")
	if err := add(r.signed("4.26.0")); !errors.Is(err, r.proxies.refuse) {
		t.Errorf("refused by a host: %v", err)
	}
	r.uses("4.25.3", "")
	r.proxies.refuse = nil
	r.must(add(r.signed("4.26.0"))) // trying again works
	r.uses("4.25.3", "4.26.0")
}

func TestLostExceptionsNeedAnAdministrator(t *testing.T) {
	r := newRig(t)
	r.proxies.config.Sites = []model.Site{{Name: "shop", WAF: model.SiteWAF{Exclusions: []model.Exclusion{{RuleID: 4253}, {RuleID: 1}, {RuleID: 99}}}}}
	_, err := r.Add(t.Context(), r.signed("4.26.0"))
	r.must(err)
	st, err := r.Status(t.Context())
	r.must(err)
	if gone := st.Staged.Gone; len(gone) != 1 || gone[0] != (Gone{"shop", 4253}) || st.Staged.Added != 1 || st.Staged.Removed != 1 {
		t.Errorf("status %+v", st.Staged)
	}
	over := time.Now().Add(Trial + time.Hour)
	r.refused("the end of the trial", r.finish(t.Context(), over))
	r.refused("use without knowing", r.Enforce(t.Context(), "4.26.0", []int{1}))
	r.must(r.Accept(t.Context(), []int{4253}))
	r.must(r.finish(t.Context(), over))
	r.uses("4.26.0", "")
}

func TestRulesOfANewImage(t *testing.T) {
	r := newRig(t)
	r.restart("4.26.0")
	r.uses("4.25.3", "")
	if r.fresh != "4.26.0" {
		t.Fatalf("the new rules were not noticed: %q", r.fresh)
	}
	r.must(r.Stage(t.Context(), r.fresh))
	r.must(r.Discard(t.Context()))
	r.restart("4.26.0") // the administrator said no
	if r.fresh != "" {
		t.Error("rules come back after they were discarded")
	}
	for _, v := range []string{"4.27.0", "4.28.0", "4.29.0", "4.30.0", "4.31.0"} {
		_, err := r.Add(t.Context(), r.signed(v))
		r.must(err)
		r.must(r.Enforce(t.Context(), v, nil))
	}
	st, err := r.Status(t.Context())
	r.must(err)
	if len(st.Kept) != 3 || st.Kept[0].Version != "4.30.0" || st.Kept[2].Version != "4.28.0" {
		t.Errorf("kept %+v", st.Kept)
	}
}

func TestOnlyNewFindingsCount(t *testing.T) {
	r := newRig(t)
	_, err := r.Add(t.Context(), r.signed("4.26.0"))
	r.must(err)
	now := time.Now().UnixMilli()
	r.must(r.Store.AddLocalAttacks(t.Context(), []attack.Event{{At: now, Request: "both", Trial: "4.26.0"}, {At: now, Request: "both", Blocked: true},
		{At: now, Request: "new", Trial: "4.26.0"}, {At: now, Request: "late", Trial: "4.24.0"}}))
	st, err := r.Status(t.Context())
	r.must(err)
	list, err := r.Store.Attacks(t.Context(), store.AttackFilter{Trial: "4.26.0", Limit: 10})
	if err != nil || st.Staged.Findings != 1 || len(list) != 1 || list[0].Request != "new" {
		t.Errorf("%d findings, %+v, %v", st.Staged.Findings, list, err)
	}
	if usual, err := r.Store.Attacks(t.Context(), store.AttackFilter{Limit: 10}); err != nil || len(usual) != 1 {
		t.Errorf("the usual list has %d events, %v", len(usual), err)
	}
}

func TestFeed(t *testing.T) {
	r := newRig(t)
	files := map[string][]byte{"4.26.0": r.signed("4.26.0"), "4.27.0": r.signed("4.27.0")}
	r.Feed = feed.New(serve(t, files))
	offer, err := r.Check(t.Context())
	if err != nil || offer.Version != "4.27.0" || offer.Changelog != "about 4.27.0" {
		t.Fatalf("offer %+v, %v", offer, err)
	}
	r.refused("another version", r.Fetch(t.Context(), "4.26.0"))
	r.must(r.Fetch(t.Context(), "4.27.0"))
	r.uses("4.25.3", "4.27.0")
	if offer, err := r.Check(t.Context()); err != nil || offer.Version != "" {
		t.Errorf("offer during the trial: %+v, %v", offer, err)
	}
	r.refused("nothing on offer", r.Fetch(t.Context(), ""))
	files["4.28.0"] = r.signed("4.27.0") // an old pack under a new name
	r.Feed = feed.New(serve(t, files))
	if _, err := r.Check(t.Context()); err == nil {
		t.Error("a pack under a wrong name was offered")
	}
}
