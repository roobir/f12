package e2e

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

func member(t *testing.T, s *httptest.Server) model.Member {
	host, port, err := net.SplitHostPort(s.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	n, _ := strconv.Atoi(port)
	return model.Member{Address: host, Port: n, Weight: 1, State: model.MemberEnabled}
}

func pool(id string, members ...model.Member) model.Pool {
	return model.Pool{ID: id, Name: id, Algorithm: "round_robin", Members: members}
}

func site(id, host, poolID string) model.Site {
	return model.Site{ID: id, Name: id, Enabled: true, Kind: model.KindHTTP, Hostnames: []string{host}, PoolID: poolID}
}

// client sends every hostname to F12's ports and never follows redirects.
func (r *rig) client() *http.Client {
	return &http.Client{Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{ForceAttemptHTTP2: true, TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			DialContext: func(ctx context.Context, n, addr string) (net.Conn, error) {
				_, port, _ := net.SplitHostPort(addr)
				var d net.Dialer
				return d.DialContext(ctx, n, "127.0.0.1:"+port)
			}}}
}

func (r *rig) url(host, path string) string {
	return "https://" + host + ":" + strconv.Itoa(r.https) + path
}

func (r *rig) get(url string, headers ...string) (*http.Response, string) {
	r.t.Helper()
	req, _ := http.NewRequestWithContext(r.t.Context(), http.MethodGet, url, nil)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Add(headers[i], headers[i+1])
	}
	res, err := r.client().Do(req)
	if err != nil {
		r.t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return res, string(body)
}

// put creates or replaces an object in the draft.
func (r *rig) put(kind, id string, v any) {
	r.t.Helper()
	body, err := json.Marshal(v)
	if err != nil {
		r.t.Fatal(err)
	}
	objects, err := r.store.Objects(r.t.Context())
	if err != nil {
		r.t.Fatal(err)
	}
	o := store.Object{Kind: kind, ID: id, Body: body}
	for _, x := range objects {
		if x.Kind == kind && x.ID == id {
			o.Version = x.Version
		}
	}
	if err := r.store.Put(r.t.Context(), o); err != nil {
		r.t.Fatal(err)
	}
}

func (r *rig) commit() {
	r.t.Helper()
	if _, err := r.ctl.Commit(r.t.Context(), "test", ""); err != nil {
		r.t.Fatal(err)
	}
}
