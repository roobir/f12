package engine

import (
	"cmp"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// Answer is what a visitor gets on the front page of a site.
type Answer struct {
	Host   string
	Status int // zero without an answer
}

// Hosts lists the names of the sites that an Envoy serves now. It reads what Envoy itself says, so it also works
// beside a version of F12 before this one.
func Hosts(ctx context.Context, socket string) ([]string, error) {
	raw, err := Get(ctx, socket, "/config_dump")
	if err != nil {
		return nil, err
	}
	var all any
	if err := json.Unmarshal([]byte(raw), &all); err != nil {
		return nil, fmt.Errorf("the settings of Envoy: %w", err)
	}
	names := []string{}
	collect(all, &names)
	slices.Sort(names)
	return slices.Compact(names), nil
}

func collect(at any, names *[]string) {
	switch v := at.(type) {
	case []any:
		for _, one := range v {
			collect(one, names)
		}
	case map[string]any:
		if domains, ok := v["domains"].([]any); ok && v["name"] != "misdirected" {
			for _, d := range domains {
				if name, _ := d.(string); name != "" && name != "*" {
					*names = append(*names, name)
				}
			}
		}
		for _, one := range v {
			collect(one, names)
		}
	}
}

// Ask opens the front page of every site through the proxy at these addresses, as a visitor from this machine would.
func Ask(ctx context.Context, hosts []string, https, http string) []Answer {
	out := make([]Answer, len(hosts))
	gate := make(chan struct{}, 16)
	var wg sync.WaitGroup
	for i, host := range hosts {
		wg.Go(func() {
			gate <- struct{}{}
			defer func() { <-gate }()
			name := strings.Replace(host, "*", "f12-check", 1)
			out[i] = Answer{Host: host, Status: cmp.Or(front(ctx, "https", name, https), front(ctx, "http", name, http))}
		})
	}
	wg.Wait()
	return out
}

func front(ctx context.Context, scheme, host, address string) int {
	client := &http.Client{Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{DisableKeepAlives: true,
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}, //nolint:gosec // the question is whether it answers; F12 watches certificates itself
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, "tcp", address)
			}}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, scheme+"://"+host+"/", http.NoBody)
	if err != nil {
		return 0
	}
	req.Header.Set("User-Agent", "F12 check")
	res, err := client.Do(req)
	if err != nil {
		return 0
	}
	res.Body.Close()
	return res.StatusCode
}
