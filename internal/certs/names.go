package certs

// The names in a certificate: hostnames and IP addresses, which X.509 keeps apart.

import (
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"net"
	"net/netip"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
)

// MaxNames is Let's Encrypt's limit per certificate. It is enough for the others too.
const MaxNames = 100

// Names returns what a certificate is valid for.
func Names(c *x509.Certificate) []string {
	out := append([]string{}, c.DNSNames...) // never nil: an authority has no names, and JSON would say null
	for _, ip := range c.IPAddresses {
		out = append(out, ip.String())
	}
	return out
}

// CleanNames checks names that people typed. Each is a hostname, with or without "*.", or an IP address.
func CleanNames(in []string) ([]string, error) {
	out := []string{}
	for _, n := range in {
		n = strings.ToLower(strings.TrimSpace(n))
		if ip, err := netip.ParseAddr(n); err == nil && ip.Zone() == "" {
			n = ip.Unmap().String()
		} else if !model.ValidHost(n) {
			return nil, errors.New("\"" + n + "\" is not a hostname or an IP address")
		}
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	if len(out) == 0 || len(out) > MaxNames {
		return nil, errors.New("enter between 1 and 100 names")
	}
	return out, nil
}

// split puts each name where a certificate wants it.
func split(names []string) (hosts []string, ips []net.IP) {
	for _, n := range names {
		if ip := net.ParseIP(n); ip != nil {
			ips = append(ips, ip)
		} else {
			hosts = append(hosts, n)
		}
	}
	return hosts, ips
}

// commonName is the first hostname. A longer one is not allowed there, and an address would look like a
// hostname to some programs. Browsers only read the list of names anyway.
func commonName(names []string) string {
	hosts, _ := split(names)
	if len(hosts) == 0 || len(hosts[0]) > 64 {
		return ""
	}
	return hosts[0]
}

// subjectFor names the owner of a certificate that F12 makes. An empty subject would confuse old programs.
func subjectFor(names []string) pkix.Name {
	if n := commonName(names); n != "" {
		return pkix.Name{CommonName: n}
	}
	return pkix.Name{Organization: []string{"F12"}}
}
