// Package served looks at a proxy as a visitor does: which certificate does it show for a name?
package served

import (
	"context"
	"crypto/tls"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/roobir/f12/internal/certs"
)

const (
	// MaxNames per look, as every name costs a connection.
	MaxNames = 50
	within   = 2 * time.Second
	atOnce   = 8
)

// Address is where to reach a proxy that listens on bind and port, from the same machine.
func Address(bind string, port int) string {
	if ip, err := netip.ParseAddr(bind); err != nil || ip.IsUnspecified() {
		bind = "127.0.0.1"
	}
	return net.JoinHostPort(bind, strconv.Itoa(port))
}

// Look returns the fingerprint of the certificate for each name; it is empty if there was none.
func Look(ctx context.Context, address string, names []string) map[string]string {
	ctx, cancel := context.WithTimeout(ctx, within)
	defer cancel()
	names = names[:min(len(names), MaxNames)]
	out := make(map[string]string, len(names))
	var mu sync.Mutex
	var wait sync.WaitGroup
	places := make(chan struct{}, atOnce)
	for _, name := range names {
		wait.Go(func() {
			places <- struct{}{}
			defer func() { <-places }()
			found := look(ctx, address, name)
			mu.Lock()
			defer mu.Unlock()
			out[name] = found
		})
	}
	wait.Wait()
	return out
}

func look(ctx context.Context, address, name string) (fingerprint string) {
	// The certificate is what this is about, so any will do. It is read while connecting, because a
	// site that wants a certificate from its visitors ends the connection after showing its own.
	d := tls.Dialer{Config: &tls.Config{MinVersion: tls.VersionTLS12, ServerName: strings.Replace(name, "*", "f12-check", 1), NextProtos: []string{"http/1.1"},
		InsecureSkipVerify: true, //nolint:gosec // nothing is sent; see above
		VerifyConnection: func(c tls.ConnectionState) error {
			if len(c.PeerCertificates) > 0 {
				fingerprint = certs.Fingerprint(c.PeerCertificates[0].Raw)
			}
			return nil
		}}}
	if c, err := d.DialContext(ctx, "tcp", address); err == nil {
		_ = c.Close() // nothing was sent
	}
	return fingerprint
}
