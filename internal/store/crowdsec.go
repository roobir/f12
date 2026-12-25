package store

// The key for the CrowdSec server. Like a client secret, it belongs to the address it was entered for.

import (
	"context"
	"errors"
)

const crowdSecKey = "crowdsec-key/"

// SetCrowdSecKey stores the key for the server at this address.
func (s *Store) SetCrowdSecKey(ctx context.Context, url, key string) error {
	return s.SetSecret(ctx, crowdSecKey+url, []byte(key))
}

// CrowdSecKey returns the key for the server at this address, or ErrNotFound.
func (s *Store) CrowdSecKey(ctx context.Context, url string) ([]byte, error) {
	return s.Secret(ctx, crowdSecKey+url)
}

// HasCrowdSecKey reports whether there is one.
func (s *Store) HasCrowdSecKey(ctx context.Context, url string) (bool, error) {
	_, err := s.CrowdSecKey(ctx, url)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}
