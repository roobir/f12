package e2e

// Encrypted persistence cookies where a site has more than one pool.

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
)

func sticky(p model.Pool, encrypted bool) model.Pool {
	p.Persistence = model.Persistence{Kind: "cookie", CookieName: "f12", TTLSecs: 600, Encrypted: encrypted}
	return p
}

// Two pools with the same servers, for example with other limits, share a cookie as they always did.
func TestPoolsShareAnEncryptedCookie(t *testing.T) {
	r := start(t)
	members := []model.Member{member(t, named(t, "a")), member(t, named(t, "b")), member(t, named(t, "c"))}
	r.put("pools", "app", sticky(pool("app", members...), true))
	r.put("pools", "api", sticky(pool("api", members...), true))
	s := site("s", "x.test", "app")
	s.Rules = []model.Rule{{Name: "api", PathKind: "prefix", Path: "/api", Action: "pool", PoolID: "api"}}
	r.put("sites", "s", s)
	r.commit()
	res, body := r.get(r.url("x.test", "/"))
	cookie, _, _ := strings.Cut(res.Header.Get("Set-Cookie"), ";")
	for range 9 {
		for _, path := range []string{"/api", "/"} {
			res, again := r.get(r.url("x.test", path), "Cookie", cookie)
			if again[0] != body[0] || res.Header.Get("Set-Cookie") != "" {
				t.Fatalf("%s: a visitor of %c got %c and the cookie %q", path, body[0], again[0], res.Header.Get("Set-Cookie"))
			}
		}
	}
}

// The cookie of the main pool also holds the address of a canary, which may be one to hide.
func TestAnEncryptedCanaryStaysHidden(t *testing.T) {
	r := start(t)
	r.put("pools", "main", sticky(pool("main", member(t, named(t, "a"))), false))
	r.put("pools", "new", sticky(pool("new", member(t, named(t, "z"))), true))
	s := site("s", "x.test", "main")
	s.Rules = []model.Rule{{Name: "new", PathKind: "prefix", Path: "/", Action: "pool", PoolID: "main", CanaryPoolID: "new", CanaryPercent: 50}}
	r.put("sites", "s", s)
	r.commit()
	seen := false
	for range 60 {
		res, body := r.get(r.url("x.test", "/"))
		cookie, _, _ := strings.Cut(res.Header.Get("Set-Cookie"), ";")
		raw, _ := base64.StdEncoding.DecodeString(strings.Trim(strings.TrimPrefix(cookie, "f12="), `"`))
		seen = seen || body[0] == 'z'
		if strings.Contains(string(raw), "127.0.0.1") {
			t.Fatalf("the cookie %q shows the address of %c", cookie, body[0])
		}
	}
	if !seen {
		t.Fatal("nobody reached the canary")
	}
}
