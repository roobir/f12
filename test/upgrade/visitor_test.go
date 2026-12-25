package upgrade

// The visitor of the site: single requests and constant load.

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

func (r *rig) visitor() *http.Client {
	return &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{ForceAttemptHTTP2: true, TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		DialContext: func(ctx context.Context, n, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, n, r.public)
		}}}
}

func fetch(c *http.Client, host string) error {
	res, err := c.Get("https://" + host + "/")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if body, _ := io.ReadAll(res.Body); string(body) != "backend" {
		return errors.New(res.Status)
	}
	return nil
}

func (r *rig) siteWorks(host string) {
	r.t.Helper()
	var err error
	defer func() {
		if err != nil {
			r.t.Logf("last answer from the site: %v", err)
		}
	}()
	r.eventually("the site", func() bool { err = fetch(r.visitor(), host); return err == nil })
}

// load requests the site until the returned function is called, which fails the test on any error.
func (r *rig) load(host string) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	var good, bad atomic.Int64
	var first atomic.Value
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			c := r.visitor()
			for ctx.Err() == nil {
				if err := fetch(c, host); err != nil {
					bad.Add(1)
					first.CompareAndSwap(nil, err.Error())
				} else {
					good.Add(1)
				}
			}
		})
	}
	return func() {
		r.t.Helper()
		cancel()
		wg.Wait()
		r.t.Logf("%d requests, %d failed", good.Load()+bad.Load(), bad.Load())
		if bad.Load() > 0 || good.Load() < 100 {
			r.t.Errorf("traffic was affected; first error: %v", first.Load())
		}
	}
}
