package auth

// One-time codes from an authenticator app (TOTP, RFC 6238) and the recovery codes for the day
// the app is gone.

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // RFC 6238 with SHA-1 is what every app supports; HMAC does not need collision resistance
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/roobir/f12/internal/store"
)

// ErrCodeNeeded is only told to someone who knows the password.
var ErrCodeNeeded = errors.New("enter the code from your authenticator app")

// ErrWrongCode covers wrong and used codes alike.
var ErrWrongCode = errors.New("this code is not correct or was used before; wait for the next one")

const (
	codeSecretSize = 20
	codePeriod     = 30 // seconds
	recoveryCodes  = 10
)

var codeEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewCodeSecret returns a secret for an authenticator app, and the address that a QR code hands
// to the app. The account tells several F12 installations apart.
func NewCodeSecret(account string) (secret, address string) {
	b := make([]byte, codeSecretSize)
	rand.Read(b)
	secret = codeEncoding.EncodeToString(b)
	return secret, "otpauth://totp/F12:" + url.PathEscape(account) + "?issuer=F12&secret=" + secret
}

func codeAt(secret []byte, step int64) string {
	mac := hmac.New(sha1.New, secret)
	_ = binary.Write(mac, binary.BigEndian, step) // a hash never fails to write
	sum := mac.Sum(nil)
	at := sum[len(sum)-1] & 15
	return fmt.Sprintf("%06d", binary.BigEndian.Uint32(sum[at:])&0x7fffffff%1_000_000)
}

// stepOf finds the time step of a code. One step either way makes up for clocks that differ and
// for slow typing.
func stepOf(secret []byte, code string, now time.Time) (int64, bool) {
	current := now.Unix() / codePeriod
	for step := current - 1; step <= current+1; step++ {
		if subtle.ConstantTimeCompare([]byte(codeAt(secret, step)), []byte(code)) == 1 {
			return step, true
		}
	}
	return 0, false
}

// NewSecondFactor checks that an app has the secret and makes the recovery codes, which only
// exist in readable form in the answer.
func NewSecondFactor(secret, code string) (f store.SecondFactor, recovery []string, err error) {
	f.Secret, err = codeEncoding.DecodeString(secret)
	if err != nil || len(f.Secret) != codeSecretSize {
		return f, nil, errors.New("this secret does not come from F12; start again")
	}
	step, ok := stepOf(f.Secret, compact(code), time.Now())
	if !ok {
		return f, nil, fmt.Errorf("this code does not match; check that your phone and F12 agree on the time, which is %s here", time.Now().UTC().Format("15:04:05 UTC"))
	}
	f.Step = step
	recovery, f.Recovery = NewRecoveryCodes()
	return f, recovery, nil
}

// NewRecoveryCodes makes codes of 80 random bits, and their hashes for the database.
func NewRecoveryCodes() (codes, hashes []string) {
	for range recoveryCodes {
		t := rand.Text()[:16]
		codes = append(codes, strings.Join([]string{t[:4], t[4:8], t[8:12], t[12:]}, "-"))
		hashes = append(hashes, TokenHash(t))
	}
	return codes, hashes
}

// compact undoes what people and apps add for readability.
func compact(code string) string {
	return strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(code)))
}

// UseCode checks a one-time or recovery code of this user and uses it up.
func UseCode(ctx context.Context, s *store.Store, u *store.User, code string) (recovery bool, err error) {
	code = compact(code)
	if len(code) != 6 {
		return true, wrongIfNotFound(s.UseRecoveryCode(ctx, u.ID, TokenHash(code)))
	}
	secret, err := s.CodeSecret(ctx, u.ID)
	if err != nil {
		return false, fmt.Errorf("read the code secret of %s: %w", u.Name, err)
	}
	step, ok := stepOf(secret, code, time.Now())
	if !ok {
		return false, ErrWrongCode
	}
	return false, wrongIfNotFound(s.UseCodeStep(ctx, u.ID, step))
}

func wrongIfNotFound(err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return ErrWrongCode
	}
	return err
}
