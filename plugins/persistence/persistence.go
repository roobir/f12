// Package persistence embeds the script that encrypts the cookies which keep visitors on one server.
// Envoy writes the address of the server into them as plain base64, and believes what comes back.
package persistence

import (
	"crypto/hmac"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
)

//go:embed hmac.lua
var hash string

//go:embed seal.lua
var seal string

// Script is the whole program for Envoy.
var Script = hash + "\n" + seal

// Keys derives the two keys of a cookie from the key of the installation, in hex as the script wants
// them: one hides the address, the other proves that F12 wrote it. They belong to the name of the cookie
// and not to the pool, as pools with the same servers and name share a cookie. Envoy only follows a
// cookie to servers of the pool that is asked.
func Keys(installation []byte, cookie string) (hide, prove string) {
	return derive(installation, "hide/"+cookie), derive(installation, "prove/"+cookie)
}

func derive(key []byte, purpose string) string {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(purpose)) // never fails, see its documentation
	return hex.EncodeToString(h.Sum(nil))
}
