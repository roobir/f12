// Package compile turns a validated configuration into Envoy v3 resources. It is a pure
// function: the same input always gives byte-identical output, so versions can be hashes.
package compile

import (
	"net/netip"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/wrapperspb"

	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/waf"
)

// Certificate is a ready certificate with its key, both PEM.
type Certificate struct {
	ID    string
	Names []string
	Chain []byte
	Key   []byte
}

// Input is everything the compiler needs.
type Input struct {
	Config *model.Config
	Certs  []Certificate // never empty; the first one answers unknown names
	// Addresses holds resolved member hostnames, see Endpoints.
	Addresses  map[string][]netip.Addr
	Bind       string
	HTTPPort   int
	HTTPSPort  int
	HealthPort int                     // for load balancers; 0 turns it off
	SignIn     map[string]SignInSecret // by provider
	CookieKey  []byte                  // protects encrypted persistence cookies
	WAF        waf.Installation        // empty where F12 runs without the attack filter
	Blocklist  string                  // the file with blocked addresses; it is there on every host
	Requests   bool                    // tell F12 about each one, see package access
	HealthLog  string                  // where Envoy writes why a server fails its check; a path of every host
	Roots      string                  // the file with the authorities that the system trusts; also on every host
}

// Output is the resource set of one node, grouped by xDS type.
type Output struct {
	Listeners, Routes, Clusters, Endpoints, Secrets []proto.Message
	// Rules are the packs that must be on the disk of the host before Envoy gets the rest.
	Rules []rulepack.Ref
	// Schemas are files that must be there just as early, see package schemas.
	Schemas map[string][]byte
}

type compiler struct {
	Input
	pools     map[string]model.Pool
	monitors  map[string]model.Monitor
	rewrites  map[string]model.RewriteProfile
	tls       map[string]model.TLSProfile
	providers map[string]model.IdentityProvider
	scripts   map[string]model.Script
	err       error
}

// Compile builds the resources. The configuration must have passed Validate.
func Compile(in Input) (*Output, error) {
	c := &compiler{Input: in, pools: map[string]model.Pool{}, monitors: map[string]model.Monitor{},
		rewrites: map[string]model.RewriteProfile{}, tls: map[string]model.TLSProfile{}, providers: map[string]model.IdentityProvider{}, scripts: map[string]model.Script{}}
	for _, v := range in.Config.Pools {
		c.pools[v.ID] = v
	}
	for _, v := range in.Config.Monitors {
		c.monitors[v.ID] = v
	}
	for _, v := range in.Config.Rewrites {
		c.rewrites[v.ID] = v
	}
	for _, v := range in.Config.TLS {
		c.tls[v.ID] = v
	}
	for _, v := range in.Config.Identity {
		c.providers[v.ID] = v
	}
	for _, v := range in.Config.Scripts {
		c.scripts[v.ID] = v
	}
	backends := in.Config.Backends()
	out := &Output{Endpoints: Endpoints(backends, in.Addresses), Rules: c.packs(), Schemas: c.schemas()}
	c.listeners(out)
	for _, p := range backends {
		out.Clusters = append(out.Clusters, c.cluster(p))
	}
	for _, cert := range in.Certs {
		out.Secrets = append(out.Secrets, secret(cert))
	}
	out.Secrets = append(out.Secrets, c.signInSecrets()...)
	return out, c.err
}

// pack wraps a message in Any with stable field order.
func (c *compiler) pack(m proto.Message) *anypb.Any {
	a := &anypb.Any{}
	if err := anypb.MarshalFrom(a, m, proto.MarshalOptions{Deterministic: true}); err != nil && c.err == nil {
		c.err = err
	}
	return a
}

func secs(n int) *durationpb.Duration      { return &durationpb.Duration{Seconds: int64(n)} }
func boolean(b bool) *wrapperspb.BoolValue { return wrapperspb.Bool(b) }

// u32 converts numbers that Validate has already limited to a small positive range.
func u32(n int) *wrapperspb.UInt32Value { return wrapperspb.UInt32(uint32(n)) } //nolint:gosec // see above

func address(host string, port int, udp bool) *corev3.Address {
	a := &corev3.SocketAddress{Address: host, PortSpecifier: &corev3.SocketAddress_PortValue{PortValue: u32(port).Value}}
	if udp {
		a.Protocol = corev3.SocketAddress_UDP
	}
	return &corev3.Address{Address: &corev3.Address_SocketAddress{SocketAddress: a}}
}

// ads says "fetch this over the same stream as everything else".
func ads() *corev3.ConfigSource {
	return &corev3.ConfigSource{ResourceApiVersion: corev3.ApiVersion_V3,
		ConfigSourceSpecifier: &corev3.ConfigSource_Ads{Ads: &corev3.AggregatedConfigSource{}}}
}

func cidrs(list []string) []*corev3.CidrRange {
	out := make([]*corev3.CidrRange, 0, len(list))
	for _, s := range list {
		if p, err := netip.ParsePrefix(s); err == nil {
			out = append(out, &corev3.CidrRange{AddressPrefix: p.Addr().String(), PrefixLen: u32(p.Bits())})
		}
	}
	return out
}
