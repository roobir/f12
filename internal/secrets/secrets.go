// Package secrets encrypts values at rest. Each value gets its own random AES-256-GCM data key,
// itself encrypted by the master key, so rotating the master key never touches the payloads.
package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

const keySize = 32

// Box seals and opens values with a master key.
type Box struct{ master cipher.AEAD }

// New makes a Box from a 32-byte key.
func New(key []byte) (*Box, error) {
	a, err := aead(key)
	if err != nil {
		return nil, err
	}
	return &Box{a}, nil
}

func aead(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

// wrappedSize is a data key plus the 12-byte nonce and 16-byte tag added by GCM.
const wrappedSize = keySize + 28

// Seal encrypts plain. The name is authenticated, so a row cannot be swapped for another one.
func (b *Box) Seal(name string, plain []byte) ([]byte, error) {
	dataKey := make([]byte, keySize)
	rand.Read(dataKey)
	a, err := aead(dataKey)
	if err != nil {
		return nil, err
	}
	// The cipher adds a random nonce by itself, which is why none is passed.
	out := b.master.Seal(nil, nil, dataKey, []byte(name))             //nolint:gosec // see above
	return append(out, a.Seal(nil, nil, plain, []byte(name))...), nil //nolint:gosec // see above
}

// Open reverses Seal.
func (b *Box) Open(name string, sealed []byte) ([]byte, error) {
	if len(sealed) < wrappedSize {
		return nil, errors.New("secret " + name + " is truncated")
	}
	dataKey, err := b.master.Open(nil, nil, sealed[:wrappedSize], []byte(name))
	if err != nil {
		return nil, fmt.Errorf("secret %s cannot be decrypted; is this the right encryption key?", name)
	}
	a, err := aead(dataKey)
	if err != nil {
		return nil, err
	}
	return a.Open(nil, nil, sealed[wrappedSize:], []byte(name))
}
