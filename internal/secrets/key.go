package secrets

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// KeySource says where the master key may come from. Value and File are set by the operator;
// Generated is the path of the key F12 creates for itself when neither is given.
type KeySource struct {
	Value     string // F12_ENCRYPTION_KEY
	File      string // F12_ENCRYPTION_KEY_FILE
	Generated string // /data/secrets.key
}

// Box loads the master key. An operator's key and a different generated key at the same time is
// an error: picking one silently would leave half the secrets unreadable.
func (k KeySource) Box() (*Box, error) {
	if k.Value != "" && k.File != "" {
		return nil, errors.New("set F12_ENCRYPTION_KEY or F12_ENCRYPTION_KEY_FILE, not both")
	}
	generated, err := readKey(k.Generated)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var given []byte
	switch {
	case k.Value != "":
		given, err = decodeKey(k.Value, "F12_ENCRYPTION_KEY")
	case k.File != "":
		given, err = readKey(k.File)
	case generated != nil:
		return New(generated)
	default:
		return createKey(k.Generated)
	}
	if err != nil {
		return nil, err
	}
	if generated != nil && !bytes.Equal(given, generated) {
		return nil, fmt.Errorf("the configured encryption key differs from %s; remove the one that does not belong to this database", k.Generated)
	}
	return New(given)
}

func readKey(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrPermission) {
		return nil, fmt.Errorf("encryption key %s is not readable by user ID %d; change its owner or mode: %w", path, os.Getuid(), err)
	} else if err != nil {
		return nil, fmt.Errorf("read encryption key: %w", err)
	}
	return decodeKey(string(raw), path)
}

func decodeKey(text, source string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(text))
	if err != nil || len(key) != keySize {
		return nil, fmt.Errorf("the encryption key in %s must be %d bytes in base64 (openssl rand -base64 32)", source, keySize)
	}
	return key, nil
}

func createKey(path string) (*Box, error) {
	key := make([]byte, keySize)
	rand.Read(key)
	// O_EXCL: never replace a key that another process has just written.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, fmt.Errorf("create encryption key: %w", err)
	}
	_, err = f.WriteString(base64.StdEncoding.EncodeToString(key) + "\n")
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return nil, fmt.Errorf("write encryption key: %w", err)
	}
	return New(key)
}
