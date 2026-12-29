package exam

import (
	"encoding/base64"
	"net/url"
	"slices"
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/waf"
)

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// inBase64 sends a value in the address, in a form, in JSON and in a cookie.
func inBase64(value string) []Case {
	v := b64(value)
	return []Case{get("/x?v=" + url.QueryEscape(v)), sent("/x", "application/x-www-form-urlencoded", "v="+url.QueryEscape(v)),
		sent("/x", "application/json", `{"a":{"v":"`+v+`"}}`), get("/x", "Cookie", "v="+v)}
}

func TestBase64(t *testing.T) {
	attacks := []string{"<script>alert(1)</script>", "' or 1=1 -- -", "; cat /etc/passwd", "../../../../etc/passwd", "<?php system($_GET[1]); ?>", "1 UNION SELECT password FROM users"}
	harmless := []string{"grant_type=authorization_code&redirect_uri=https://app.example.com/cb", "user@example.com:Pass;word--1", "Hello world, this is normal text",
		`{"name":"O'Brien","next":"/home?a=1&b=2"}`, `{"alg":"HS256","typ":"JWT"}`, "<p>Hello <b>you</b>, it's 5 o'clock</p>", "page=2;sort=name;filter=price<100",
		"-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----", "id,name\n1,Ann\n2,Bob", "SELECT a date from the list", "/var/lib/app/data.txt"}
	profile := func(mode string) model.WAFProfile {
		p := model.DefaultWAFProfile
		p.Decode = mode
		return p
	}
	site := model.Site{ID: "s", Kind: model.KindHTTP, WAF: model.SiteWAF{Mode: model.WAFBlock}}
	with := func(p model.WAFProfile, s model.Site, value string) []verdict {
		out, err := ask(t.Context(), s, p, rules(t), "x.test", inBase64(value))
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	found := func(v verdict) bool { return slices.ContainsFunc(v.all, waf.IsCopy) }
	for _, a := range attacks {
		for i, v := range with(profile(model.DecodeWatch), site, a) {
			if v.stopped || !found(v) {
				t.Errorf("watching %q in place %d: stopped %v, rules %v", a, i, v.stopped, v.all)
			}
		}
		for i, v := range with(profile(model.DecodeBlock), site, a) {
			if !v.stopped {
				t.Errorf("%q in place %d was not blocked", a, i)
			}
		}
		for i, v := range with(profile(model.DecodeOff), site, a) {
			if v.stopped || found(v) {
				t.Errorf("%q in place %d was looked at", a, i)
			}
		}
	}
	for _, h := range harmless {
		for i, v := range with(profile(model.DecodeWatch), site, h) {
			if v.stopped || found(v) {
				t.Errorf("harmless %q in place %d: rules %v", h, i, v.all)
			}
		}
	}
	// A plus sign that arrives as a space, and lines as in a mail.
	for _, v := range []string{"/x?v=" + b64("<script>alert(document.cookie)</script>"), "/x?v=" + url.QueryEscape(b64("<script>alert(1)</script>")[:20]+"\r\n"+b64("<script>alert(1)</script>")[20:])} {
		if out, err := ask(t.Context(), site, profile(model.DecodeBlock), rules(t), "x.test", []Case{get(v)}); err != nil || !out[0].stopped {
			t.Errorf("%s passes: %v", v, err)
		}
	}
	// An exception for a rule and a parameter covers its decoded form.
	first := with(profile(model.DecodeWatch), site, attacks[0])[0].all
	for _, id := range first {
		if from, is := rulepack.Original(id); is {
			site.WAF.Exclusions = append(site.WAF.Exclusions, model.Exclusion{RuleID: from, Target: "ARGS_GET:v"})
		}
	}
	for _, mode := range []string{model.DecodeWatch, model.DecodeBlock} {
		if v := with(profile(mode), site, attacks[0])[0]; v.stopped || found(v) {
			t.Errorf("an exception does not work with %q: %v", mode, v.all)
		}
	}
}
