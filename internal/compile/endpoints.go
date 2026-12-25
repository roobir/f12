package compile

import (
	"net/netip"
	"slices"
	"strings"

	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	endpointv3 "github.com/envoyproxy/go-control-plane/envoy/config/endpoint/v3"
	"google.golang.org/protobuf/proto"

	"github.com/roobir/f12/internal/model"
)

var states = map[string]corev3.HealthStatus{
	model.MemberEnabled: corev3.HealthStatus_UNKNOWN, // health checks decide
	model.MemberDrain:   corev3.HealthStatus_DRAINING,
	model.MemberOffline: corev3.HealthStatus_UNHEALTHY,
}

// Endpoints turns pool members into Envoy endpoints. addresses holds resolved hostnames; a name
// without an entry has no endpoint yet. Every host does this for itself, as a name may mean
// something else, or nothing, on another host.
func Endpoints(pools []model.Pool, addresses map[string][]netip.Addr) []proto.Message {
	out := make([]proto.Message, 0, len(pools))
	for _, p := range pools {
		out = append(out, endpoints(p, addresses))
	}
	return out
}

// endpoints places members in Envoy priorities. Envoy needs these to be 0,1,2... without gaps,
// so the groups in use are numbered in order.
func endpoints(p model.Pool, addresses map[string][]netip.Addr) *endpointv3.ClusterLoadAssignment {
	groups := map[int]*endpointv3.LocalityLbEndpoints{}
	order := []int{}
	for _, m := range p.Members {
		for _, ip := range resolve(m.Address, addresses) {
			g := groups[m.Group]
			if g == nil {
				g = &endpointv3.LocalityLbEndpoints{}
				groups[m.Group] = g
				order = append(order, m.Group)
			}
			g.LbEndpoints = append(g.LbEndpoints, &endpointv3.LbEndpoint{
				HealthStatus: states[m.State], LoadBalancingWeight: u32(max(m.Weight, 1)),
				HostIdentifier: &endpointv3.LbEndpoint_Endpoint{Endpoint: &endpointv3.Endpoint{Hostname: m.Address, Address: address(ip.String(), m.Port, false)}}})
		}
	}
	slices.Sort(order)
	out := &endpointv3.ClusterLoadAssignment{ClusterName: clusterName(p.ID)}
	for i, g := range order {
		groups[g].Priority = uint32(i)
		out.Endpoints = append(out.Endpoints, groups[g])
	}
	if len(order) > 0 {
		need := 1
		if order[0] == 0 {
			need = max(p.MinActive, 1)
		}
		out.Policy = &endpointv3.ClusterLoadAssignment_Policy{OverprovisioningFactor: u32(overprovision(need, len(groups[order[0]].LbEndpoints)))}
	}
	return out
}

// overprovision returns the factor at which the first group still takes all traffic with
// "need" healthy members out of total. Envoy works in whole percents, so round like it does.
func overprovision(need, total int) int {
	share := min(100, 100*need/total)
	return (10000 + share - 1) / max(share, 1)
}

func resolve(host string, addresses map[string][]netip.Addr) []netip.Addr {
	if ip, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{ip}
	}
	return addresses[strings.ToLower(host)]
}
