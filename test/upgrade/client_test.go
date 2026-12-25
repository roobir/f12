package upgrade

// The administrator: calls to the F12 API.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"

	"github.com/roobir/f12/internal/api"
)

func (r *rig) call(method, path string, body, out any) error {
	raw, _ := json.Marshal(body)
	req, err := http.NewRequest(method, "https://"+r.admin+"/api/v1/"+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	res, err := r.browser.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	answer, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 300 {
		return fmt.Errorf("%s %s: %s %s", method, path, res.Status, answer)
	}
	if out == nil || len(answer) == 0 {
		return nil
	}
	return json.Unmarshal(answer, out)
}

func (r *rig) must(method, path string, body any) {
	r.t.Helper()
	if err := r.call(method, path, body, nil); err != nil {
		r.t.Fatal(err)
	}
}

func (r *rig) setUp() {
	r.t.Helper()
	r.setUpFrom(func() string { return r.docker("logs", r.name) })
}

func (r *rig) setUpFrom(log func() string) {
	r.t.Helper()
	var code string
	r.eventually("the setup code in the log", func() bool {
		m := codeRE.FindStringSubmatch(log())
		if m != nil {
			code = m[1]
		}
		return m != nil
	})
	r.eventually("the first administrator", func() bool {
		return r.call("POST", "setup", map[string]string{"token": code, "name": "admin", "password": password, "view": "quick"}, nil) == nil
	})
}

func (r *rig) addSite(host string) {
	r.t.Helper()
	port := r.host.Listener.Addr().(*net.TCPAddr).Port
	object := func(kind, id string, body map[string]any) map[string]any {
		body["id"], body["name"] = id, id
		return map[string]any{"kind": kind, "id": id, "version": 0, "body": body}
	}
	r.must("PUT", "draft", []any{
		object("pools", "p", map[string]any{"algorithm": "round_robin", "members": []any{map[string]any{"address": r.backend, "port": port, "weight": 1, "state": "enabled"}}}),
		object("sites", "s", map[string]any{"enabled": true, "kind": "http", "hostnames": []string{host}, "poolId": "p"})})
	r.must("POST", "publish", map[string]string{"comment": "test"})
}

func (r *rig) status() *api.Status {
	var s api.Status
	if r.call("GET", "status", nil, &s) != nil {
		return nil // restarting
	}
	return &s
}

func (r *rig) install(v string) {
	r.t.Helper()
	// The update stops the process that answers this request, so losing the answer is normal.
	if err := r.call("POST", "update/"+v, nil, nil); err != nil && !strings.Contains(err.Error(), "EOF") {
		r.t.Fatal(err)
	}
}
