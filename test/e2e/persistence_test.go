package e2e

// Encrypted persistence cookies. The cookies are checked with Go's own cryptography, as the script in
// Envoy has to bring its own.

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"net"
	"strconv"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/plugins/persistence"
)

func prf(key string, parts ...[]byte) []byte {
	raw, _ := hex.DecodeString(key)
	h := hmac.New(sha256.New, raw)
	h.Write(bytes.Join(parts, nil))
	return h.Sum(nil)
}

// opened returns what Envoy wrote into a sealed cookie.
func opened(t *testing.T, value, hide, prove string) []byte {
	t.Helper()
	raw, err := hex.DecodeString(value)
	if err != nil || len(raw) != 96 {
		t.Fatalf("sealed cookie %q: %d bytes, %v", value, len(raw), err)
	}
	tag, text := raw[:16], raw[16:]
	for i := range text {
		at := binary.BigEndian.AppendUint32(nil, uint32(i/32*32+1))
		text[i] ^= prf(hide, tag, at)[i%32]
	}
	if !hmac.Equal(tag, prf(prove, text)[:16]) {
		t.Fatalf("the tag of %q is wrong", value)
	}
	plain, err := base64.StdEncoding.DecodeString(strings.TrimRight(string(text), " "))
	if err != nil {
		t.Fatal(err)
	}
	return plain
}

// another returns a digit that is not this one.
func another(digit byte) string {
	if digit == '0' {
		return "1"
	}
	return "0"
}

func TestEncryptedPersistence(t *testing.T) {
	r := start(t)
	a, b := member(t, named(t, "a")), member(t, named(t, "b"))
	address := func(m model.Member) string { return net.JoinHostPort(m.Address, strconv.Itoa(m.Port)) }
	publish := func(encrypted bool, ttl int) {
		p := pool("p", a, b)
		p.Persistence = model.Persistence{Kind: "cookie", CookieName: "f12", TTLSecs: ttl, Encrypted: encrypted}
		r.put("pools", "p", p)
		r.put("sites", "s", site("s", "x.test", "p"))
		r.commit()
	}
	// pinned finds the cookie of a visitor of a.
	pinned := func() (value, attributes string) {
		t.Helper()
		for range 50 {
			if res, body := r.get(r.url("x.test", "/")); strings.HasPrefix(body, "a ") {
				cookie, rest, _ := strings.Cut(res.Header.Get("Set-Cookie"), ";")
				return strings.Trim(strings.TrimPrefix(cookie, "f12="), `"`), rest
			}
		}
		t.Fatal("nobody reached a")
		return "", ""
	}
	// stays reports whether a cookie always leads to a, and the answers leave it alone.
	stays := func(cookie string) bool {
		for range 16 {
			res, body := r.get(r.url("x.test", "/"), "Cookie", cookie)
			if !strings.HasPrefix(body, "a ") || res.Header.Get("Set-Cookie") != "" {
				return false
			}
		}
		return true
	}
	publish(false, 600)
	plain, _ := pinned()
	if raw, _ := base64.StdEncoding.DecodeString(plain); !bytes.Contains(raw, []byte(address(a))) {
		t.Errorf("an ordinary cookie should be as before, got %q", plain)
	}
	if !stays("f12=" + plain) {
		t.Error("an ordinary cookie does not work")
	}

	for _, ttl := range []int{600, 0} {
		publish(true, ttl)
		sealed, attributes := pinned()
		for _, want := range []string{"HttpOnly", "Secure", "SameSite=Lax", "Path=/"} {
			if !strings.Contains(attributes, want) {
				t.Errorf("attributes %q lack %s", attributes, want)
			}
		}
		key, err := r.store.CookieKey(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		hide, prove := persistence.Keys(key, "f12")
		if got := opened(t, sealed, hide, prove); !bytes.Contains(got, []byte(address(a))) {
			t.Errorf("the cookie holds %q, not %s", got, address(a))
		}
		for _, good := range []string{"f12=" + sealed, "one=1; f12=" + sealed + "; two=2", `f12="` + sealed + `"`, "f12=" + plain + "; f12=" + sealed} {
			if !stays(good) {
				t.Errorf("%q does not lead to a", good)
			}
		}
		end := len(sealed) - 1
		for _, bad := range []string{plain, sealed[:end] + another(sealed[end]), another(sealed[0]) + sealed[1:], sealed[:len(sealed)-32], sealed + sealed, strings.ToUpper(sealed), "", "%"} {
			for _, form := range []string{"f12=" + bad, " f12 = " + bad, "x=1;f12=\"" + bad + "\""} {
				if stays(form) {
					t.Errorf("%q should not count", form)
				}
			}
		}
	}

	// Long headers that are hard to search must not hold up the proxy.
	for _, hard := range []string{"f12; a" + strings.Repeat(" ", 50_000) + "b", strings.Repeat("f12="+strings.Repeat("0", 192)+";", 90)} {
		r.quick("x.test", "/", "Cookie", hard)
	}
}
