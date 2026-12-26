package authority

// The authority of this installation: stored encrypted, and watching over what it signed.

import (
	"context"
	"errors"
	"sync"

	"github.com/google/uuid"

	"github.com/roobir/f12/internal/store"
)

const (
	// Secret is where the authority is stored. An F12 before 0.1.2 does not look there, and only sees
	// the certificates, which it serves like imported ones.
	Secret = "sites/authority"
	// leafDays is short enough to forget about a lost key, and far below what any device refuses.
	leafDays = 90
)

// ErrNone means that nobody has set up an authority yet.
var ErrNone error = Refused("there is no own authority yet; an administrator can create it on the Certificates page")

// Service signs certificates and renews them.
type Service struct {
	store   *store.Store
	publish func(context.Context) error // sends new certificates to the proxy
	mu      sync.Mutex                  // one change at a time
}

// NewService creates the service; publish is called after certificates have changed.
func NewService(s *store.Store, publish func(context.Context) error) *Service {
	return &Service{store: s, publish: publish}
}

// Get returns the authority, or ErrNone.
func (s *Service) Get(ctx context.Context) (*Root, error) { return Load(ctx, s.store) }

// Load reads the authority of an installation, or returns ErrNone.
func Load(ctx context.Context, st *store.Store) (*Root, error) {
	text, err := st.Secret(ctx, Secret)
	if errors.Is(err, store.ErrNotFound) {
		return nil, ErrNone
	} else if err != nil {
		return nil, err
	}
	return Parse(text)
}

// Create sets up an authority. If there is one, the new one takes its place and signs everything
// again, so people have to trust the new one on their devices.
func (s *Service) Create(ctx context.Context, name string, domains []string) (*Root, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	root, err := New(name, domains)
	if err != nil {
		return nil, err
	}
	own, err := s.own(ctx)
	if err != nil {
		return nil, err
	}
	for _, c := range own {
		if n := root.Outside(c.Names); n != "" {
			return nil, Refused("the certificate for " + n + " is in use and would be outside these domains; add its domain, or delete it first")
		}
	}
	if err := s.store.SetSecret(ctx, Secret, root.Text()); err != nil {
		return nil, err
	}
	return root, s.renew(ctx)
}

// Delete forgets the authority, unless something still depends on it.
func (s *Service) Delete(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	own, err := s.own(ctx)
	if err != nil {
		return err
	}
	if len(own) > 0 {
		return Refused("the certificate for " + own[0].Names[0] + " comes from this authority; delete such certificates first")
	}
	return s.store.DeleteSecret(ctx, Secret)
}

// Order signs a certificate and stores it. The caller gives it to the proxy.
func (s *Service) Order(ctx context.Context, kind string, names []string) (*store.Certificate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	root, err := s.Get(ctx)
	if err != nil {
		return nil, err
	}
	c := store.Certificate{ID: uuid.NewString(), Names: names, Source: store.SourceOwn, KeyKind: kind}
	if err := s.sign(ctx, root, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Service) sign(ctx context.Context, root *Root, c *store.Certificate) error {
	pair, err := root.issue(c.KeyKind, c.Names)
	if err != nil {
		return err
	}
	if c.Chain != "" {
		if _, err := s.store.Certificate(ctx, c.ID); err != nil {
			return err // someone deleted it in the meantime; saving would bring it back
		}
	}
	c.Status, c.NotAfter, c.Chain, c.LastError = store.CertReady, pair.Leaf.NotAfter.Unix(), string(pair.Chain), ""
	return s.store.SaveIssued(ctx, *c, pair.Key)
}

func (s *Service) own(ctx context.Context) (out []store.Certificate, err error) {
	list, err := s.store.Certificates(ctx)
	for _, c := range list {
		if c.Source == store.SourceOwn {
			out = append(out, c)
		}
	}
	return out, err
}
