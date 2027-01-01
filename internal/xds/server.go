// Package xds serves configuration to Envoy over one ADS stream and reports whether Envoy
// accepted it. Versions are content hashes, so an unchanged resource type is never re-sent.
package xds

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"sync"
	"time"

	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	discoveryv3 "github.com/envoyproxy/go-control-plane/envoy/service/discovery/v3"
	"github.com/envoyproxy/go-control-plane/pkg/cache/types"
	cachev3 "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	"github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	serverv3 "github.com/envoyproxy/go-control-plane/pkg/server/v3"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	"github.com/roobir/f12/internal/compile"
)

// Server holds the per-node snapshots and the acknowledgement state.
type Server struct {
	cache cachev3.SnapshotCache

	mu      sync.Mutex
	streams map[int64]string            // stream -> node
	state   map[string]map[string]reply // node -> type -> last reply
	refused map[string]error            // node -> see remember
	changed chan struct{}               // closed and replaced on every reply
}

type reply struct{ acked, rejected, message string }

// New creates an empty server.
func New() *Server {
	return &Server{cache: cachev3.NewSnapshotCache(true, cachev3.IDHash{}, nil),
		streams: map[int64]string{}, state: map[string]map[string]reply{}, refused: map[string]error{}, changed: make(chan struct{})}
}

// Register adds the ADS service to a gRPC server.
func (s *Server) Register(ctx context.Context, g *grpc.Server) {
	discoveryv3.RegisterAggregatedDiscoveryServiceServer(g, serverv3.NewServer(ctx, s.cache, serverv3.CallbackFuncs{
		StreamRequestFunc: s.onRequest,
		StreamClosedFunc: func(id int64, _ *corev3.Node) {
			s.mu.Lock()
			defer s.mu.Unlock()
			delete(s.streams, id)
			s.wake()
		},
	}))
}

func (s *Server) onRequest(id int64, r *discoveryv3.DiscoveryRequest) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if n := r.GetNode().GetId(); n != "" {
		s.streams[id] = n
	}
	node := s.streams[id]
	if s.state[node] == nil {
		s.state[node] = map[string]reply{}
	}
	if r.GetResponseNonce() == "" { // first request on the stream, not an answer to anything
		if v := r.GetVersionInfo(); v != "" { // but Envoy says what it runs already
			s.state[node][r.GetTypeUrl()] = reply{acked: v}
		}
		s.wake()
		return nil
	}
	v := s.state[node][r.GetTypeUrl()]
	if e := r.GetErrorDetail(); e != nil {
		v.rejected, v.message = "pending", e.GetMessage()
	} else {
		v = reply{acked: r.GetVersionInfo()}
	}
	s.state[node][r.GetTypeUrl()] = v
	s.wake()
	return nil
}

func (s *Server) wake() {
	close(s.changed)
	s.changed = make(chan struct{})
}

// WaitConnected reports whether a node has an open stream, giving it up to limit to appear.
func (s *Server) WaitConnected(ctx context.Context, node string, limit time.Duration) bool {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	for {
		s.mu.Lock()
		changed, found := s.changed, false
		for _, n := range s.streams {
			found = found || n == node
		}
		s.mu.Unlock()
		if found {
			return true
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return false
		}
	}
}

var order = []string{resource.ClusterType, resource.EndpointType, resource.ListenerType, resource.RouteType, resource.SecretType}

// Versions maps each resource type to the version a node should run.
type Versions map[string]string

func build(out *compile.Output) (*cachev3.Snapshot, Versions, error) {
	byType := map[string][]proto.Message{resource.ClusterType: out.Clusters, resource.EndpointType: out.Endpoints,
		resource.ListenerType: out.Listeners, resource.RouteType: out.Routes, resource.SecretType: out.Secrets}
	snap, versions := &cachev3.Snapshot{}, Versions{}
	for _, t := range order {
		h, items := sha256.New(), []types.Resource{}
		if t == resource.EndpointType {
			// Envoy asks for the endpoints of a cluster again when anything else about it changes. It
			// only gets an answer, and only then uses the changed cluster, if they are new as well.
			h.Write([]byte(versions[resource.ClusterType]))
		}
		for _, m := range byType[t] {
			raw, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
			if err != nil {
				return nil, nil, err
			}
			h.Write([]byte(strconv.Itoa(len(raw)) + ":")) // hash writes never fail
			h.Write(raw)
			items = append(items, m)
		}
		versions[t] = hex.EncodeToString(h.Sum(nil)[:8])
		snap.Resources[cachev3.GetResponseType(t)] = cachev3.NewResources(versions[t], items)
	}
	return snap, versions, snap.Consistent()
}
