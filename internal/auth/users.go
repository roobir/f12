package auth

// Checking the name and password of a user, and starting a session.

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/roobir/f12/internal/store"
)

// decoy looks like the hash of a password that nobody knows. Its parts are random, as making a real one would take
// 64 MiB at every start.
var decoy = "argon2id$" + randomPart(16) + "$" + randomPart(32)

func randomPart(size int) string {
	b := make([]byte, size)
	rand.Read(b)
	return base64.RawStdEncoding.EncodeToString(b)
}

// CheckUser finds the user with this name and password.
func CheckUser(ctx context.Context, s *store.Store, name, password string) (*store.User, error) {
	u, err := s.UserByName(ctx, strings.ToLower(strings.TrimSpace(name)))
	if errors.Is(err, store.ErrNotFound) {
		Verify(password, decoy) // same work as for a real user, so timing reveals nothing
		return nil, ErrDenied
	} else if err != nil {
		return nil, err
	}
	if !Verify(password, u.Password) {
		return nil, ErrDenied
	}
	if u.TemporaryUntil > 0 && time.Now().Unix() >= u.TemporaryUntil {
		return nil, ErrExpired
	}
	return u, nil
}

// StartSession signs a user in and returns the token for the cookie, and how long it lives.
func StartSession(ctx context.Context, s *store.Store, u *store.User) (string, time.Duration, error) {
	token, life := Token(), SessionLife
	if u.External {
		life = externalLife
	}
	return token, life, s.AddSession(ctx, TokenHash(token), u.ID, time.Now().Add(life))
}
