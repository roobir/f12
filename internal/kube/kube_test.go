package kube

import (
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTakingTheService(t *testing.T) {
	var sent map[string]any
	refuse := false
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Header.Get("Authorization") != "Bearer token":
			w.WriteHeader(http.StatusUnauthorized)
		case refuse:
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"no rights"}`))
		case r.Method == "GET" && r.URL.Path == "/api/v1/namespaces/web/services/f12-control":
			_, _ = w.Write([]byte(`{"metadata":{"uid":"u-1"}}`))
		case r.Method == "PATCH" && r.URL.Path == "/apis/discovery.k8s.io/v1/namespaces/web/endpointslices/f12-control" && r.URL.Query().Get("force") == "true":
			_ = json.NewDecoder(r.Body).Decode(&sent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	dir := t.TempDir()
	for name, text := range map[string]string{"token": "token\n", "namespace": "web",
		"ca.crt": string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}))} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s := &Service{Name: "f12-control", Pod: "f12-control-1", IP: "10.42.0.7", Ports: map[string]int{"admin": 8181}, server: server.URL, accountDir: dir}
	if err := s.take(t.Context()); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(sent)
	for _, want := range []string{`"addresses":["10.42.0.7"]`, `"addressType":"IPv4"`, `"uid":"u-1"`, `"port":8181`, `"kubernetes.io/service-name":"f12-control"`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("%s is not in %s", want, raw)
		}
	}
	refuse = true
	if err := s.take(t.Context()); err == nil || !strings.Contains(err.Error(), "no rights") {
		t.Errorf("without rights: %v", err)
	}
}

func TestOutsideOfKubernetes(t *testing.T) {
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	if s, err := FromEnv(nil); s != nil || err != nil {
		t.Errorf("not asked for: %v %v", s, err)
	}
	t.Setenv("F12_KUBERNETES_SERVICE", "f12-control")
	if _, err := FromEnv(nil); err == nil {
		t.Error("half a configuration was accepted")
	}
}
