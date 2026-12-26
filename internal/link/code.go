package link

// The code with which a host joins.

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
)

// Code is what an administrator carries from the control host to a new one.
type Code struct {
	Address     string `json:"a"` // host:port of the control host
	Fingerprint string `json:"f"` // of the internal authority
	Secret      string `json:"s"` // works once
}

const codePrefix = "f12join_"

// ErrBadCode means a join code was not copied completely.
var ErrBadCode = errors.New("this is not a complete join code; copy it again")

// String encodes the code.
func (c Code) String() string {
	raw, err := json.Marshal(c) //nolint:gosec // carrying the secret is the purpose of a code
	if err != nil {
		panic(err) // three strings always encode
	}
	return codePrefix + base64.RawURLEncoding.EncodeToString(raw)
}

// ParseCode is the reverse of String.
func ParseCode(text string) (Code, error) {
	var c Code
	body, ok := strings.CutPrefix(strings.TrimSpace(text), codePrefix)
	raw, err := base64.RawURLEncoding.DecodeString(body)
	if !ok || err != nil || json.Unmarshal(raw, &c) != nil || c.Address == "" || c.Fingerprint == "" || c.Secret == "" {
		return Code{}, ErrBadCode
	}
	return c, nil
}
