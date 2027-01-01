package xds

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	cachev3 "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	"github.com/envoyproxy/go-control-plane/pkg/resource/v3"

	"github.com/roobir/f12/internal/compile"
)

// ErrRejected means Envoy refused the configuration and still runs the previous one.
var ErrRejected = errors.New("the proxy rejected this configuration")

// ErrUnconfirmed means Envoy did not answer in time; it will receive the configuration when it connects.
var ErrUnconfirmed = errors.New("the proxy has not confirmed this configuration yet")

// Push hands a node its resources and waits for the verdict. On rejection the previous
// resources are put back, so a later reconnect cannot pick up the refused ones.
func (s *Server) Push(ctx context.Context, node string, out *compile.Output) error {
	snap, want, err := build(out)
	if err != nil {
		return err
	}
	before, _ := s.cache.GetSnapshot(node)
	refused := s.recall(node)
	pending := []string{}
	s.mu.Lock()
	if s.state[node] == nil {
		s.state[node] = map[string]reply{}
	}
	for _, t := range order {
		// Endpoints are only requested while there are clusters.
		if before == nil || before.GetVersion(t) != want[t] {
			if t != resource.EndpointType || len(out.Endpoints) > 0 {
				pending = append(pending, t)
			}
		}
		v := s.state[node][t]
		v.rejected, v.message = "", ""
		s.state[node][t] = v
	}
	s.mu.Unlock()
	if len(pending) == 0 {
		return refused // the same as before is refused again
	}
	s.remember(node, nil)
	if err := s.cache.SetSnapshot(ctx, node, snap); err != nil {
		return err
	}
	err = s.wait(ctx, node, pending, want)
	if errors.Is(err, ErrRejected) && (before == nil || refused != nil) {
		s.remember(node, err) // there is nothing to put back; the proxy keeps what it has
	} else if errors.Is(err, ErrRejected) {
		if e := s.cache.SetSnapshot(context.WithoutCancel(ctx), node, before.(*cachev3.Snapshot)); e != nil {
			return errors.Join(err, e)
		}
	}
	return err
}

// remember keeps the refusal of the first resources since the start, which stay in the cache.
func (s *Server) remember(node string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refused[node] = err
}

func (s *Server) recall(node string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.refused[node]
}

// Confirm waits for the verdict on what an earlier Push left unconfirmed.
func (s *Server) Confirm(ctx context.Context, node string, out *compile.Output) error {
	_, want, err := build(out)
	if err != nil {
		return err
	}
	return s.wait(ctx, node, slices.DeleteFunc(slices.Clone(order), func(t string) bool {
		return t == resource.EndpointType && len(out.Endpoints) == 0 // never requested
	}), want)
}

func (s *Server) wait(ctx context.Context, node string, pending []string, want Versions) error {
	for {
		s.mu.Lock()
		changed, done := s.changed, true
		for _, t := range pending {
			v := s.state[node][t]
			if v.rejected != "" {
				s.mu.Unlock()
				return fmt.Errorf("%w: %s", ErrRejected, strings.TrimSpace(v.message))
			}
			done = done && v.acked == want[t]
		}
		s.mu.Unlock()
		if done {
			return nil
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return ErrUnconfirmed
		}
	}
}
