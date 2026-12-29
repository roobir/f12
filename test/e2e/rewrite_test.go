package e2e

import (
	"crypto/tls"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/model"
)

type seen struct {
	Host, SNI, XFH, XFP, XFF, Origin, Referer, Spoof, Forwarded, User, URL, Address string
}

// tlsBackend presents a certificate for *.cloud.home.test only.
func tlsBackend(t *testing.T) (*httptest.Server, string) {
	pair, err := certs.SelfSigned("*.cloud.home.test")
	if err != nil {
		t.Fatal(err)
	}
	kp, _ := tls.X509KeyPair(pair.Chain, pair.Key)
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header
		if l := r.URL.Query().Get("location"); l != "" {
			h2 := w.Header()
			h2.Set("Location", l)
			h2.Add("Set-Cookie", "a=1; Domain=app.cloud.home.test; Path=/; Expires=Wed, 21 Oct 2065 07:28:00 GMT")
			h2.Add("Set-Cookie", "b=2; domain=.cloud.home.test; HttpOnly")
			h2.Add("Set-Cookie", "c=3; Path=/; Secure")
			h2.Add("Set-Cookie", "d=4; Domain=other.test")
			w.WriteHeader(302)
			return
		}
		json.NewEncoder(w).Encode(seen{r.Host, r.TLS.ServerName, h.Get("X-Forwarded-Host"), h.Get("X-Forwarded-Proto"),
			h.Get("X-Forwarded-For"), h.Get("Origin"), h.Get("Referer"), h.Get("X-Envoy-Retry-On"), h.Get("Forwarded"), h.Get("Remote-User"), h.Get("X-Original-URL"), h.Get("True-Client-IP")})
	}))
	s.TLS = &tls.Config{Certificates: []tls.Certificate{kp}}
	s.StartTLS()
	t.Cleanup(s.Close)
	return s, string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: pair.Leaf.Raw}))
}

func rewriteRig(t *testing.T, p model.RewriteProfile) *rig {
	r := start(t)
	backend, ca := tlsBackend(t)
	pl := pool("p", member(t, backend))
	pl.UpstreamTLS = model.UpstreamTLS{Enabled: true, Verify: true, CAPEM: ca}
	r.put("pools", "p", pl)
	p.ID, p.Name, p.Origin, p.Location, p.Cookies = "rw", "rw", true, true, true
	r.put("rewrites", "rw", p)
	s := site("s", "*.home.test", "p")
	s.RewriteID = "rw"
	r.put("sites", "s", s)
	r.commit()
	return r
}

func TestWildcardRewrite(t *testing.T) {
	checkRewrite(rewriteRig(t, model.RewriteProfile{Match: "*.home.test", To: "*.cloud.home.test"}))
}

func TestRegexRewrite(t *testing.T) {
	checkRewrite(rewriteRig(t, model.RewriteProfile{Regex: true, Match: `^(.*)\.home\.test$`, To: "$1.cloud.home.test"}))
}

func checkRewrite(r *rig) {
	t, port := r.t, ":"+strconv.Itoa(r.https)
	_, body := r.get(r.url("app.home.test", "/"), "Origin", "https://app.home.test"+port, "Referer", "https://app.home.test"+port+"/x?y=1",
		"X-Forwarded-For", "6.6.6.6", "X-Forwarded-Host", "evil.test", "X-Forwarded-Proto", "http", "X-Envoy-Retry-On", "5xx", "Forwarded", "for=6.6.6.6", "Remote-User", "admin", "X-Original-URL", "/admin", "True-Client-IP", "6.6.6.6")
	var got seen
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("%v in %q", err, body)
	}
	want := seen{Host: "app.cloud.home.test", SNI: "app.cloud.home.test", XFH: "app.home.test", XFP: "https", XFF: "127.0.0.1",
		Origin: "https://app.cloud.home.test" + port, Referer: "https://app.cloud.home.test" + port + "/x?y=1"}
	if got != want {
		t.Errorf("backend saw\n %+v, want\n %+v", got, want)
	}
	for in, want := range map[string]string{
		"https://app.cloud.home.test/in?next=https://app.cloud.home.test/": "https://app.home.test" + port + "/in?next=https://app.cloud.home.test/",
		"http://app.cloud.home.test:8080/x":                                "https://app.home.test" + port + "/x",
		"https://auth.cloud.home.test/login":                               "https://auth.home.test" + port + "/login",
		"/relative":                                                        "/relative",
		"https://github.com/login":                                         "https://github.com/login",
		"https://evilcloud.home.test/":                                     "https://evilcloud.home.test/",
		"https://a@app.cloud.home.test/":                                   "https://a@app.cloud.home.test/",
	} {
		req, _ := http.NewRequest("GET", r.url("app.home.test", "/"), nil)
		q := req.URL.Query()
		q.Set("location", in)
		req.URL.RawQuery = q.Encode()
		res, _ := r.get(req.URL.String())
		if l := res.Header.Get("Location"); l != want {
			t.Errorf("Location %q became %q, want %q", in, l, want)
		}
		cookies := res.Header.Values("Set-Cookie")
		wantCookies := []string{"a=1; Domain=app.home.test; Path=/; Expires=Wed, 21 Oct 2065 07:28:00 GMT",
			"b=2; domain=.home.test; HttpOnly", "c=3; Path=/; Secure", "d=4; Domain=other.test"}
		if len(cookies) != 4 {
			t.Fatalf("got %d cookies: %q", len(cookies), cookies)
		}
		for i := range cookies {
			if cookies[i] != wantCookies[i] {
				t.Errorf("cookie %q, want %q", cookies[i], wantCookies[i])
			}
		}
	}
}
