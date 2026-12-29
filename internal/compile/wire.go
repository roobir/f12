package compile

// How a compiled configuration travels to another host.

import (
	"encoding/json"
	"fmt"

	discoveryv3 "github.com/envoyproxy/go-control-plane/envoy/service/discovery/v3"
	"github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/rulepack"
)

type wire struct {
	Resources []byte         `json:"resources"` // a DiscoveryResponse with every resource except endpoints
	Pools     []model.Pool   `json:"pools"`     // only what Endpoints needs
	Rules     []rulepack.Ref `json:"rules,omitempty"`
	// Schemas are files by name, see package schemas. A host older than 0.1.6 ignores them.
	Schemas map[string][]byte `json:"schemas,omitempty"`
}

// Marshal encodes everything but the endpoints, which the receiving host works out from pools.
// Equal input gives equal bytes.
func (o *Output) Marshal(pools []model.Pool) ([]byte, error) {
	all := &discoveryv3.DiscoveryResponse{}
	for _, list := range [][]proto.Message{o.Clusters, o.Listeners, o.Routes, o.Secrets} {
		for _, m := range list {
			a := &anypb.Any{}
			if err := anypb.MarshalFrom(a, m, proto.MarshalOptions{Deterministic: true}); err != nil {
				return nil, err
			}
			all.Resources = append(all.Resources, a)
		}
	}
	raw, err := proto.MarshalOptions{Deterministic: true}.Marshal(all)
	if err != nil {
		return nil, err
	}
	out := wire{Resources: raw, Rules: o.Rules, Schemas: o.Schemas}
	for _, p := range pools {
		out.Pools = append(out.Pools, model.Pool{ID: p.ID, Members: p.Members, MinActive: p.MinActive})
	}
	return json.Marshal(out)
}

// Unmarshal is the reverse of Marshal. The endpoints are left for the caller to fill in.
func Unmarshal(raw []byte) (*Output, []model.Pool, error) {
	var in wire
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, nil, err
	}
	var all discoveryv3.DiscoveryResponse
	if err := proto.Unmarshal(in.Resources, &all); err != nil {
		return nil, nil, err
	}
	out := &Output{Rules: in.Rules, Schemas: in.Schemas}
	into := map[string]*[]proto.Message{resource.ClusterType: &out.Clusters, resource.ListenerType: &out.Listeners,
		resource.RouteType: &out.Routes, resource.SecretType: &out.Secrets}
	for _, a := range all.GetResources() {
		list, known := into[a.GetTypeUrl()]
		if !known {
			return nil, nil, fmt.Errorf("unknown kind of setting %s; update this host", a.GetTypeUrl())
		}
		m, err := a.UnmarshalNew()
		if err != nil {
			return nil, nil, err
		}
		*list = append(*list, m)
	}
	return out, in.Pools, nil
}
