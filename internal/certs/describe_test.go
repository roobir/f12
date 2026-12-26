package certs

import (
	"encoding/json"
	"strings"
	"testing"
)

// The interface goes through every list, so an authority without names must have an empty one, not null.
func TestDescribeChainOfAnAuthority(t *testing.T) {
	chain, err := Describe(newAuthority(t).pem)
	if err != nil {
		t.Fatal(err)
	}
	text, err := json.Marshal(chain)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(text), `"names":[]`) {
		t.Errorf("an authority without names: %s", text)
	}
}
