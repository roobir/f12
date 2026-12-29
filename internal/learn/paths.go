package learn

// Turning addresses that were seen into addresses of endpoints: /users/12 becomes /users/{number}.

import (
	"path"
	"regexp"
	"slices"
	"strings"
)

var (
	number  = regexp.MustCompile(`^[0-9]+$`)
	uuid    = regexp.MustCompile(`^[0-9a-fA-F]{8}-(?:[0-9a-fA-F]{4}-){3}[0-9a-fA-F]{12}$`)
	token   = regexp.MustCompile(`^[A-Za-z0-9_=-]*[0-9][A-Za-z0-9_=-]*$`) // when it is long
	allowed = regexp.MustCompile(`^[A-Za-z0-9_.~!$&()+=:@,;'-]+$`)
)

// These say what kind of part a name stands for; the suggestions give them a type.
const (
	aNumber = "{number}"
	aUUID   = "{uuid}"
	aToken  = "{token}"
	aName   = "{name}"
)

// assets are files that every visitor gets. One entry for their folder is enough.
var assets = []string{".css", ".js", ".mjs", ".map", ".png", ".jpg", ".jpeg", ".gif", ".svg", ".webp", ".avif", ".ico", ".woff", ".woff2", ".ttf", ".wasm"}

const longPart = 16

// general replaces the parts of an address that look like they stand for one thing among many. Such parts can also be secret,
// so they are not even kept.
func general(address string) string {
	if !strings.HasPrefix(address, "/") || strings.HasSuffix(address, "…") {
		return ""
	}
	if i := slices.Index(assets, strings.ToLower(path.Ext(address))); i >= 0 {
		folder := general(path.Dir(address))
		if folder == "/" || folder == "" {
			return address
		}
		return strings.TrimSuffix(folder, "/") + "/*"
	}
	parts := strings.Split(address[1:], "/")
	for i, p := range parts {
		switch {
		case p == "":
		case number.MatchString(p):
			parts[i] = aNumber
		case uuid.MatchString(p):
			parts[i] = aUUID
		case len(p) >= longPart && token.MatchString(p) || len(p) >= 3*longPart:
			parts[i] = aToken
		case !allowed.MatchString(p):
			parts[i] = aName
		}
	}
	if len(parts) > 1 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	return "/" + strings.Join(parts, "/")
}
