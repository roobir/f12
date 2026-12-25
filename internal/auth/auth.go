// Package auth signs administrators in: Argon2id passwords, random session tokens stored only
// as hashes, and a one-time token that protects first-run setup.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"

	"github.com/roobir/f12/internal/store"
)

// Roles, from most to least powerful.
const (
	RoleAdmin    = store.RoleAdmin
	RoleOperator = "operator"
	RoleAuditor  = "auditor"
	RoleReader   = "reader"
)

var rank = map[string]int{RoleReader: 1, RoleAuditor: 2, RoleOperator: 3, RoleAdmin: 4}

// Allows reports whether role includes the rights of need.
func Allows(role, need string) bool { return rank[role] > 0 && rank[role] >= rank[need] }

// ErrDenied never says whether the name or the password was wrong.
var ErrDenied = errors.New("the name or password is not correct")

// ErrExpired is only told to someone who knows the password.
var ErrExpired = errors.New("this temporary password has expired; ask an administrator for a new one")

// SessionLife is the absolute life of a session.
const SessionLife = 12 * time.Hour

// externalLife is shorter: only signing in again asks the provider whether somebody still belongs here.
const externalLife = 4 * time.Hour

const (
	argonTime, argonMemory, argonThreads = 3, 64 * 1024, 2
	minPassword                          = 12
)

// hashing limits parallel Argon2 runs: each needs 64 MiB, so a login flood must not exhaust memory.
var hashing = make(chan struct{}, 2)

func derive(password string, salt []byte) []byte {
	hashing <- struct{}{}
	defer func() { <-hashing }()
	return argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, 32)
}

// Hash returns a salted Argon2id hash.
func Hash(password string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	e := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("argon2id$%s$%s", e(salt), e(derive(password, salt)))
}

// Verify checks a password against a hash made by Hash.
func Verify(password, stored string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 3 {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[1])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[2])
	return err1 == nil && err2 == nil && subtle.ConstantTimeCompare(derive(password, salt), want) == 1
}

// CheckPassword applies the password rule: length matters, composition rules do not.
func CheckPassword(p string) error {
	if n := utf8.RuneCountInString(p); n < minPassword {
		return fmt.Errorf("use at least %d characters", minPassword)
	} else if len(p) > 1024 {
		return errors.New("the password is too long")
	}
	return nil
}

// temporaryLife leaves time to reach someone who is away, and closes forgotten accounts.
const temporaryLife = 7 * 24 * time.Hour

// Temporary makes a password to hand to someone, who must replace it before doing anything else.
// It returns its hash and the time it stops working, too.
func Temporary() (password, hash string, until int64) {
	t := rand.Text() // at least 128 random bits in letters and digits that are not mistaken for each other
	password = strings.Join([]string{t[:6], t[6:12], t[12:18], t[18:24]}, "-")
	return password, Hash(password), time.Now().Add(temporaryLife).Unix()
}

// Token returns 256 random bits for cookies and one-time codes.
func Token() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// TokenHash is what the database keeps instead of the token.
func TokenHash(t string) string {
	sum := sha256.Sum256([]byte(t))
	return hex.EncodeToString(sum[:])
}

var decoy = Hash(Token())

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
