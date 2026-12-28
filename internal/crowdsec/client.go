// Package crowdsec follows the decisions of a CrowdSec server: which addresses to block, and for
// how long. F12 is what CrowdSec calls a bouncer.
package crowdsec

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"time"
	"unique"

	"github.com/roobir/f12/internal/release"
)

const (
	patience = 2 * time.Minute // a full list can take a while on a small computer
	brief    = 10 * time.Second
	maxSize  = 256 << 20
)

// Server is where the decisions come from.
type Server struct {
	URL, CAPEM, Key string
}

// decision as CrowdSec sends it. Duration is what is left of it.
type decision struct {
	ID       int64  `json:"id"`
	Duration string `json:"duration"`
	Scope    string `json:"scope"`
	Type     string `json:"type"`
	Value    string `json:"value"`
	Origin   string `json:"origin"`
	Scenario string `json:"scenario"`
}

type news struct {
	New     []decision `json:"new"`
	Deleted []decision `json:"deleted"`
}

// entry is a decision that F12 carries out.
type entry struct {
	network netip.Prefix
	until   int64
	why     unique.Handle[Reason]
}

// Check finds out whether the server accepts the key. It does not disturb the stream of decisions,
// for which the server remembers how far each key has read.
func Check(ctx context.Context, s Server) error {
	ctx, cancel := context.WithTimeout(ctx, brief)
	defer cancel()
	res, err := s.ask(ctx, http.MethodHead, "")
	if err != nil {
		return err
	}
	return res.Body.Close()
}

// pull asks for all decisions or, without all, for the changes since the last time. The server
// counts by key and address, so a key belongs to one F12.
func (s Server) pull(ctx context.Context, all bool) (*news, error) {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	// Without dedup=false, a short block could end a longer one for the same address.
	res, err := s.ask(ctx, http.MethodGet, fmt.Sprintf("?startup=%t&scopes=ip,range&dedup=false", all))
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var out news
	if err := json.NewDecoder(io.LimitReader(res.Body, maxSize)).Decode(&out); err != nil {
		return nil, fmt.Errorf("CrowdSec sent something unexpected: %w", err)
	}
	return &out, nil
}

func (s Server) ask(ctx context.Context, method, query string) (*http.Response, error) {
	config := &tls.Config{MinVersion: tls.VersionTLS12}
	if s.CAPEM != "" {
		config.RootCAs = x509.NewCertPool()
		if !config.RootCAs.AppendCertsFromPEM([]byte(s.CAPEM)) {
			return nil, errors.New("the CA bundle has no PEM certificate")
		}
	}
	// A new connection every ten seconds costs less than looking after an idle one.
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: config, Proxy: http.ProxyFromEnvironment, DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }} // the key must not go elsewhere
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimSuffix(s.URL, "/")+"/v1/decisions/stream"+query, nil)
	if err != nil {
		return nil, errors.New("the address of CrowdSec is not valid")
	}
	req.Header.Set("X-Api-Key", s.Key)
	req.Header.Set("User-Agent", "f12/"+release.Current)
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("CrowdSec did not answer: %w", err)
	}
	if res.StatusCode == http.StatusOK {
		return res, nil
	}
	_ = res.Body.Close()
	if res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusUnauthorized {
		return nil, errors.New("CrowdSec does not accept the key")
	}
	return nil, fmt.Errorf("CrowdSec answered with status %d; check the address", res.StatusCode)
}

// block returns the range and end of a decision that F12 can carry out. It only knows blocking: a
// decision to show a captcha is milder than that, and is left out.
func (d decision) block(now time.Time) (p netip.Prefix, until int64, ok bool) {
	left, err := time.ParseDuration(d.Duration)
	if err != nil || !strings.EqualFold(d.Type, "ban") {
		return p, 0, false
	}
	switch strings.ToLower(d.Scope) {
	case "ip":
		a, err := netip.ParseAddr(d.Value)
		if err != nil {
			return p, 0, false
		}
		a = a.Unmap().WithZone("")
		p = netip.PrefixFrom(a, a.BitLen())
	case "range":
		if p, err = netip.ParsePrefix(d.Value); err != nil || p.Bits() == 0 { // nobody means the whole internet
			return p, 0, false
		}
		p = p.Masked()
	default:
		return p, 0, false
	}
	return p, now.Add(left).Unix(), true
}
