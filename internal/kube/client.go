package kube

// The connection to the API server.

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// client reads the files each time, because Kubernetes replaces the token every hour.
func (s *Service) client() (*http.Client, string, error) {
	ca, err1 := os.ReadFile(filepath.Join(s.accountDir, "ca.crt"))
	namespace, err2 := os.ReadFile(filepath.Join(s.accountDir, "namespace"))
	if err := errors.Join(err1, err2); err != nil {
		return nil, "", err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(ca) {
		return nil, "", errors.New("the certificate of the Kubernetes API server is unreadable")
	}
	return &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}}, string(namespace), nil
}

func (s *Service) call(ctx context.Context, c *http.Client, method, path string, in, out any) error {
	token, err := os.ReadFile(filepath.Join(s.accountDir, "token"))
	if err != nil {
		return err
	}
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, s.server+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+string(bytes.TrimSpace(token)))
	if method == http.MethodPatch {
		req.Header.Set("Content-Type", "application/apply-patch+yaml") // JSON is YAML
	}
	res, err := c.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= http.StatusMultipleChoices {
		var status struct{ Message string }
		_ = json.Unmarshal(raw, &status) // the code says enough without it
		return fmt.Errorf("%s: %s", res.Status, status.Message)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(raw, out)
}
