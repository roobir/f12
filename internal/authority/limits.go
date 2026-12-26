package authority

// What an authority may vouch for: domains with everything below them, and networks.

import (
	"crypto/x509"
	"net"
	"net/netip"
	"slices"
	"strings"

	"golang.org/x/net/publicsuffix"

	"github.com/roobir/f12/internal/model"
)

const (
	maxDomains = 20
	// nowhere stands for "no hostname at all" in a certificate for networks only. Excluding every
	// hostname says the same, but Apple's devices ignore that. The name cannot exist.
	nowhere = "f12.invalid"
)

type limits struct {
	domains  []string
	networks []netip.Prefix
}

// parseLimits checks what an administrator entered. A whole public suffix, such as com or co.uk,
// belongs to nobody, so an authority for it would only be good for harm.
func parseLimits(in []string) (l limits, err error) {
	for _, d := range in {
		d = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(d)), "*.")
		if n, ok := network(d); ok {
			if widest := map[bool]int{true: 8, false: 16}[n.Addr().Is4()]; n.Bits() < widest && n.String() != "fc00::/7" {
				return l, Refused(d + " is too wide for an authority; enter the networks of your own servers")
			}
			if !slices.Contains(l.networks, n) {
				l.networks = append(l.networks, n)
			}
			continue
		}
		if !model.ValidHost(d) {
			return l, Refused("\"" + d + "\" is not a domain such as home.example, or a network such as 192.168.1.0/24")
		}
		if suffix, public := publicsuffix.PublicSuffix(d); public && suffix == d && d != "home.arpa" {
			return l, Refused("everyone can have a name below " + d + "; enter only domains of your own")
		}
		if !slices.Contains(l.domains, d) {
			l.domains = append(l.domains, d)
		}
	}
	if n := len(l.domains) + len(l.networks); n == 0 || n > maxDomains {
		return l, Refused("enter between 1 and 20 domains")
	}
	return l, nil
}

// network reads 192.0.2.0/24, and 192.0.2.1 as a network of one.
func network(text string) (netip.Prefix, bool) {
	if ip, err := netip.ParseAddr(text); err == nil && ip.Zone() == "" {
		ip = ip.Unmap()
		return netip.PrefixFrom(ip, ip.BitLen()), true
	}
	n, err := netip.ParsePrefix(text)
	return n.Masked(), err == nil && !n.Addr().Is4In6()
}

// into writes the limits into a certificate. A kind of name without any limit would be free, so
// addresses are ruled out if there is no network, and hostnames if there is no domain.
func (l limits) into(c *x509.Certificate) {
	c.PermittedDNSDomainsCritical = true
	c.PermittedDNSDomains = l.domains
	if len(l.domains) == 0 {
		c.PermittedDNSDomains = []string{nowhere}
	}
	v4, v6 := false, false
	for _, n := range l.networks {
		c.PermittedIPRanges = append(c.PermittedIPRanges, &net.IPNet{IP: n.Addr().AsSlice(), Mask: net.CIDRMask(n.Bits(), n.Addr().BitLen())})
		v4, v6 = v4 || n.Addr().Is4(), v6 || n.Addr().Is6()
	}
	if !v4 {
		c.ExcludedIPRanges = append(c.ExcludedIPRanges, &net.IPNet{IP: net.IPv4zero.To4(), Mask: net.CIDRMask(0, 32)})
	}
	if !v6 {
		c.ExcludedIPRanges = append(c.ExcludedIPRanges, &net.IPNet{IP: net.IPv6zero, Mask: net.CIDRMask(0, 128)})
	}
}

func limitsOf(c *x509.Certificate) limits {
	l := limits{}
	if !slices.Equal(c.PermittedDNSDomains, []string{nowhere}) {
		l.domains = c.PermittedDNSDomains
	}
	for _, n := range c.PermittedIPRanges {
		if ip, ok := netip.AddrFromSlice(n.IP); ok {
			ones, _ := n.Mask.Size()
			l.networks = append(l.networks, netip.PrefixFrom(ip, ones))
		}
	}
	return l
}

func (l limits) list() []string {
	out := slices.Clone(l.domains)
	for _, n := range l.networks {
		if n.IsSingleIP() {
			out = append(out, n.Addr().String())
		} else {
			out = append(out, n.String())
		}
	}
	return out
}

func (l limits) allow(name string) bool {
	if ip, err := netip.ParseAddr(name); err == nil {
		return slices.ContainsFunc(l.networks, func(n netip.Prefix) bool { return n.Contains(ip) })
	}
	name = strings.TrimPrefix(name, "*.")
	return slices.ContainsFunc(l.domains, func(d string) bool { return name == d || strings.HasSuffix(name, "."+d) })
}
