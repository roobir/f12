package xds

// What happens to settings that the proxy refuses. The proxy here only answers.

import (
	"context"
	"errors"
	"testing"
	"time"

	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	listenerv3 "github.com/envoyproxy/go-control-plane/envoy/config/listener/v3"
	discoveryv3 "github.com/envoyproxy/go-control-plane/envoy/service/discovery/v3"
	"github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	"google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/roobir/f12/internal/compile"
)

// answer plays a proxy that refuses the listener "bad".
func answer(s *Server) {
	for _, t := range order {
		r := &discoveryv3.DiscoveryRequest{Node: &corev3.Node{Id: "n"}, TypeUrl: t, ResponseNonce: "1"}
		if snap, err := s.cache.GetSnapshot("n"); err == nil {
			r.VersionInfo = snap.GetVersion(t)
			if _, bad := snap.GetResources(t)["bad"]; bad && t == resource.ListenerType {
				r.ErrorDetail = &status.Status{Message: "no"}
			}
		}
		_ = s.onRequest(1, r)
	}
}

func TestRefusedSettingsNeverCountAsGood(t *testing.T) {
	out := func(name string) *compile.Output {
		return &compile.Output{Listeners: []proto.Message{&listenerv3.Listener{Name: name}}}
	}
	s := New()
	push := func(name string) error {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		stop, done := make(chan struct{}), make(chan struct{})
		go func() {
			defer close(done)
			for {
				select {
				case <-stop:
					return
				case <-time.After(time.Millisecond):
					answer(s)
				}
			}
		}()
		defer func() { close(stop); <-done }()
		return s.Push(ctx, "n", out(name))
	}
	for i, step := range []struct {
		name    string
		refused bool
	}{{"bad", true}, {"bad", true}, {"good", false}, {"good", false}, {"bad", true}, {"good", false}, {"bad", true}} {
		if err := push(step.name); errors.Is(err, ErrRejected) != step.refused || !step.refused && err != nil {
			t.Errorf("step %d, %s: %v", i, step.name, err)
		}
	}
}
