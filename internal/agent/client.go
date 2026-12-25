package agent

// Requests to the control host.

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
	"net/url"
	"strings"
	"time"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/pki"
	"github.com/roobir/f12/internal/rulepack"
)

// errShutOut means the control host no longer accepts this host.
var errShutOut = errors.New("the control host does not know this host any more; it needs a new join code")

const answerWithin = 15 * time.Second

type client struct {
	http *http.Client
	base string
}

func newClient(address string, config *tls.Config) *client {
	return &client{base: "https://" + address, http: &http.Client{Transport: &http.Transport{TLSClientConfig: config, ForceAttemptHTTP2: true,
		TLSHandshakeTimeout: 10 * time.Second, IdleConnTimeout: 2 * time.Minute,
		// Notices a dead connection within seconds, although nothing is sent while waiting for news.
		HTTP2: &http.HTTP2Config{SendPingTimeout: 10 * time.Second, PingTimeout: 5 * time.Second}}}}
}

// client returns one that proves this identity.
func (id *identity) client() *client {
	return newClient(id.Address, &tls.Config{MinVersion: tls.VersionTLS13, ServerName: pki.ControlName, RootCAs: id.roots, Certificates: []tls.Certificate{id.pair}})
}

func (c *client) do(ctx context.Context, method, path string, in any) (*http.Response, error) {
	raw, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, explain(err)
	}
	if res.StatusCode < http.StatusBadRequest {
		return res, nil
	}
	defer res.Body.Close()
	text, _ := io.ReadAll(io.LimitReader(res.Body, 4096)) // the status alone already says it failed
	if res.StatusCode == http.StatusForbidden && path != link.JoinPath {
		return nil, errShutOut
	}
	return nil, errors.New(strings.TrimSpace(string(text)))
}

// send posts in and decodes the answer into out.
func (c *client) send(ctx context.Context, path string, in, out any) error {
	ctx, cancel := context.WithTimeout(ctx, answerWithin)
	defer cancel()
	res, err := c.do(ctx, http.MethodPost, path, in)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	return json.NewDecoder(res.Body).Decode(out)
}

// config waits for other settings than have. No body means there are none yet.
func (c *client) config(ctx context.Context, have string) (version string, body []byte, err error) {
	return c.wait(ctx, link.ConfigPath, have)
}

// blocklist does the same for blocked addresses.
func (c *client) blocklist(ctx context.Context, have string) (version string, body []byte, err error) {
	return c.wait(ctx, link.BlockPath, have)
}

func (c *client) wait(ctx context.Context, path, have string) (version string, body []byte, err error) {
	ctx, cancel := context.WithTimeout(ctx, link.PollFor+answerWithin)
	defer cancel()
	res, err := c.do(ctx, http.MethodGet, path+"?have="+url.QueryEscape(have), nil)
	if err != nil {
		return "", nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNoContent {
		return "", nil, nil
	}
	body, err = io.ReadAll(io.LimitReader(res.Body, link.MaxConfig))
	return res.Header.Get(link.VersionHeader), body, err
}

// rules fetches a pack of firewall rules.
func (c *client) rules(ctx context.Context, version string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, answerWithin)
	defer cancel()
	res, err := c.do(ctx, http.MethodGet, link.RulesPath+url.PathEscape(version), nil)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	return io.ReadAll(io.LimitReader(res.Body, rulepack.MaxArchive))
}

// explain adds the usual cause to errors that would otherwise send people in the wrong direction.
func explain(err error) error {
	var invalid x509.CertificateInvalidError
	if errors.As(err, &invalid) && invalid.Reason == x509.Expired {
		return fmt.Errorf("%w; check that the clocks of both hosts are right", err)
	}
	return err
}
