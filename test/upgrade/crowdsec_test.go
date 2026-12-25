package upgrade

// Blocking listed addresses in the image, where Envoy has to notice a new file by itself.

import (
	"encoding/json"
	"net"
	"net/http"
	"testing"
	"time"
)

// decisions stands in for CrowdSec. It lists the address of this test from the moment ban is called.
func (r *rig) decisions(w http.ResponseWriter, q *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	list := []any{}
	if q.Header.Get("X-Api-Key") != "key" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	for i, address := range r.banned {
		list = append(list, map[string]any{"id": i + 1, "type": "ban", "scope": "Ip", "value": address, "duration": "1h0m0s"})
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"new": list, "deleted": nil})
}

func (r *rig) ban() {
	addresses, err := net.LookupHost(driver)
	if err != nil {
		r.t.Fatal(err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.banned = addresses
}

func (r *rig) answer(host string) int {
	res, err := r.visitor().Get("https://" + host + "/")
	if err != nil {
		return 0
	}
	defer res.Body.Close()
	return res.StatusCode
}

func TestCrowdSecInTheImage(t *testing.T) {
	r := start(t)
	r.setUp()
	r.addSite("app.test")
	r.must("PUT", "draft", []any{map[string]any{"kind": "settings", "id": "settings", "version": 0, "body": map[string]any{"trustedProxies": []string{},
		"publicHttpsPort": 443, "crowdSec": map[string]any{"mode": "block", "url": r.hostURL(""), "neverBlock": []string{}}}}})
	r.must("PUT", "crowdsec/key", map[string]string{"url": r.hostURL(""), "key": "key"})
	r.must("POST", "publish", map[string]string{"comment": "crowdsec"})
	r.siteWorks("app.test")
	r.ban()
	r.eventually("the address to be blocked", func() bool { return r.answer("app.test") == http.StatusForbidden })

	// It stays blocked while F12 replaces itself.
	r.publishRelease("0.1.1")
	done, let := make(chan struct{}), 0
	go func() {
		defer close(done)
		for s := r.status(); s == nil || s.Version != "0.1.1"; s = r.status() {
			if r.answer("app.test") != http.StatusForbidden {
				let++
			}
		}
	}()
	r.install("0.1.1")
	<-done
	for range 10 {
		if time.Sleep(100 * time.Millisecond); r.answer("app.test") != http.StatusForbidden {
			let++
		}
	}
	if let > 0 {
		t.Errorf("%d requests got through during the update", let)
	}
}
