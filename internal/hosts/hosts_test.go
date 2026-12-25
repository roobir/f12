package hosts

// size-exception: the pretend host and its checks read best together.

// The control host's port for other hosts, without any proxy: who gets in, and who gets what.

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/pki"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/store/storetest"
	"github.com/roobir/f12/internal/xds"
)

type rig struct {
	*testing.T
	store   *store.Store
	service *Service
	address string
}

func newRig(t *testing.T) *rig {
	t.Parallel()
	box, err := secrets.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	st := storetest.Open(t, t.TempDir(), box)
	s, err := New(t.Context(), st)
	if err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: s.Handler()}
	go server.Serve(tls.NewListener(l, s.TLS()))
	t.Cleanup(func() { server.Close(); st.Close() })
	return &rig{t, st, s, l.Addr().String()}
}

func (r *rig) invite(name, group string, worksFor time.Duration) link.Code {
	r.Helper()
	text, _, err := Invite(r.Context(), r.store, Invitation{Name: name, Group: group, Address: r.address, WorksFor: worksFor})
	if err != nil {
		r.Fatal(err)
	}
	code, err := link.ParseCode(text)
	if err != nil {
		r.Fatal(err)
	}
	return code
}

// peer is a host as seen from outside.
type peer struct {
	*rig
	http *http.Client
}

func client(config *tls.Config) *http.Client {
	return &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: config, ForceAttemptHTTP2: true}}
}

func (r *rig) join(code link.Code) (status int, p *peer) {
	r.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		r.Fatal(err)
	}
	csr, _ := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{}, key)
	p = &peer{r, client(pki.Joining(code.Fingerprint))}
	status, body := p.call(http.MethodPost, link.JoinPath, link.JoinRequest{Secret: code.Secret, Request: csr, Version: "0.1.0"})
	if status != http.StatusOK {
		return status, nil
	}
	var got link.Certificate
	if err := json.Unmarshal(body, &got); err != nil {
		r.Fatal(err)
	}
	rawKey, _ := pki.EncodeKey(key)
	pair, err := tls.X509KeyPair(got.Certificate, rawKey)
	if err != nil {
		r.Fatal(err)
	}
	p.http = client(&tls.Config{RootCAs: r.service.root.Pool(), ServerName: pki.ControlName, Certificates: []tls.Certificate{pair}})
	return status, p
}

func (p *peer) call(method, path string, in any) (int, []byte) {
	p.Helper()
	raw, _ := json.Marshal(in)
	req, _ := http.NewRequestWithContext(p.Context(), method, "https://"+p.address+path, bytes.NewReader(raw))
	res, err := p.http.Do(req)
	if err != nil {
		p.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return res.StatusCode, body
}

func TestJoinCodeWorksOnce(t *testing.T) {
	r := newRig(t)
	code := r.invite("edge", "dmz", time.Minute)
	if status, _ := r.join(code); status != http.StatusOK {
		t.Fatalf("first use: %d", status)
	}
	if status, _ := r.join(code); status != http.StatusForbidden {
		t.Errorf("second use: %d", status)
	}
	if status, _ := r.join(r.invite("late", "dmz", -time.Second)); status != http.StatusForbidden {
		t.Errorf("expired code: %d", status)
	}
	old := r.invite("two", "dmz", time.Minute)
	r.invite("two", "dmz", time.Minute)
	if status, _ := r.join(old); status != http.StatusForbidden {
		t.Errorf("a replaced code: %d", status)
	}
	if _, _, err := Invite(t.Context(), r.store, Invitation{Name: "edge", Group: "dmz", Address: "x", WorksFor: time.Minute}); !errors.Is(err, ErrInvalid) {
		t.Errorf("a second host may take the name: %v", err)
	}
}

func TestJoiningChecksTheControlHost(t *testing.T) {
	r := newRig(t)
	code := r.invite("edge", "dmz", time.Minute)
	code.Fingerprint = strings.Repeat("0", 64)
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://"+r.address+link.JoinPath, http.NoBody)
	if _, err := client(pki.Joining(code.Fingerprint)).Do(req); !errors.Is(err, pki.ErrOtherControl) {
		t.Errorf("a control host with another identity: %v", err)
	}
}

func TestWithoutCertificateNothingWorks(t *testing.T) {
	r := newRig(t)
	p := &peer{r, client(pki.Joining(r.invite("edge", "dmz", time.Minute).Fingerprint))}
	for _, x := range [][2]string{{"GET", link.ConfigPath}, {"POST", link.ReportPath}, {"POST", link.RenewPath}} {
		if status, _ := p.call(x[0], x[1], nil); status != http.StatusUnauthorized {
			t.Errorf("%s: %d", x[1], status)
		}
	}
}

func TestGroupsAndRemoval(t *testing.T) {
	r := newRig(t)
	_, dmz := r.join(r.invite("edge", "dmz", time.Minute))
	_, inside := r.join(r.invite("inner", "default", time.Minute))
	r.service.Offer(map[string][]byte{"dmz": []byte("for the edge"), "default": []byte("internal")})
	if _, body := dmz.call("GET", link.ConfigPath, nil); string(body) != "for the edge" {
		t.Errorf("the edge got %q", body)
	}
	if _, body := inside.call("GET", link.ConfigPath, nil); string(body) != "internal" {
		t.Errorf("the internal host got %q", body)
	}

	list, _ := r.service.List(t.Context())
	if status, _ := dmz.call("POST", link.ReportPath, link.Report{Millis: 3.5, Missed: 2}); status != http.StatusOK {
		t.Fatal(status)
	}
	seen, _ := r.service.List(t.Context())
	if l := seen[0].Link; l == nil || l.Millis != 3.5 || l.Missed != 2 || l.Since == 0 || seen[1].Link != nil {
		t.Errorf("connections %+v and %+v", l, seen[1].Link)
	}
	r.service.mu.Lock()
	r.service.state[list[0].ID].contact = time.Time{} // it hung up
	r.service.mu.Unlock()
	dmz.call("GET", link.RulesPath+"none", nil)
	if back, _ := r.service.List(t.Context()); !back[0].Online || back[0].Link != nil {
		t.Errorf("a host that is back shows old figures: %+v", back[0])
	}
	version := r.service.offers["dmz"].version
	waiting := make(chan int)
	go func() {
		status, _ := dmz.call("GET", link.ConfigPath+"?have="+version, nil)
		waiting <- status
	}()
	time.Sleep(200 * time.Millisecond)
	if _, err := r.service.Remove(t.Context(), list[0].ID); err != nil { // edge sorts first
		t.Fatal(err)
	}
	select {
	case <-waiting:
	case <-time.After(20 * time.Second):
		t.Error("a removed host still waits for settings")
	}
	if log, err := r.store.Incidents(t.Context(), 0, 10); err != nil || len(log) != 3 || log[0].Code != HostRemoved || log[2].Code != HostJoined || log[2].Ended == 0 {
		t.Errorf("event log %+v %v", log, err)
	}
	r.service.Offer(map[string][]byte{"dmz": []byte("secret")})
	for _, x := range [][2]string{{"GET", link.ConfigPath}, {"POST", link.ReportPath}, {"POST", link.RenewPath}} {
		if status, _ := dmz.call(x[0], x[1], nil); status != http.StatusForbidden {
			t.Errorf("a removed host may use %s: %d", x[1], status)
		}
	}
}

func (p *peer) callInto(method, path string, in, out any) int {
	p.Helper()
	status, body := p.call(method, path, in)
	_ = json.Unmarshal(body, out)
	return status
}

func TestConfirm(t *testing.T) {
	r := newRig(t)
	_, p := r.join(r.invite("edge", "default", time.Minute))
	r.service.Offer(map[string][]byte{"default": []byte("one")})
	version := r.service.offers["default"].version
	confirm := func() error {
		ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
		defer cancel()
		return r.service.Confirm(ctx)
	}
	say := func(config, problem string) {
		p.call("POST", link.ReportPath, link.Report{EngineUp: true, Config: config, Problem: problem})
	}
	offer := func(body string) string {
		r.service.Offer(map[string][]byte{"default": []byte(body)})
		return r.service.offers["default"].version
	}
	say(version, "port in use")
	if err := confirm(); err != nil {
		t.Errorf("a host that never worked stops a change: %v", err)
	}
	say(version, "")
	if list, _ := r.service.List(t.Context()); list[0].State != Current || !list[0].Online {
		t.Errorf("after confirming: %+v", list[0])
	}
	two := offer("two")
	if err := confirm(); err != nil {
		t.Errorf("a slow host stops a change: %v", err)
	}
	say(two, "no such cipher")
	if err := confirm(); !errors.Is(err, xds.ErrRejected) || !strings.Contains(err.Error(), "edge: no such cipher") {
		t.Errorf("a refusal: %v", err)
	}
	say(offer("three"), "port in use")
	if err := confirm(); err != nil {
		t.Errorf("a host that already refused the version before stops a change: %v", err)
	}
}

func TestNeighbourJoinsUntilRemoved(t *testing.T) {
	r := newRig(t)
	path := filepath.Join(t.TempDir(), codeFile)
	read := func() link.Code {
		t.Helper()
		if err := r.service.admit(t.Context(), path, r.address); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		code, _ := link.ParseCode(string(raw))
		return code
	}
	for range 2 { // the second time its volume was lost
		if status, _ := r.join(read()); status != http.StatusOK {
			t.Fatalf("join: %d", status)
		}
	}
	list, _ := r.service.List(t.Context())
	if len(list) != 1 || list[0].Name != automaticName {
		t.Fatalf("%+v", list)
	}
	if _, err := r.service.Remove(t.Context(), list[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := r.service.admit(t.Context(), path, r.address); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a removed neighbour gets another code: %v", err)
	}
}
