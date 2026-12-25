package compile

// Addresses that must be refused, and similar ones that must not.

import (
	"regexp"
	"testing"
)

func TestClimbing(t *testing.T) {
	whole := regexp.MustCompile("^(?:" + climbing + ")$") // as Envoy matches
	for path, want := range map[string]bool{
		"/hook/..%2fadmin": true, "/hook/..%5Cadmin": true, "/hook%2f..%2Fadmin": true, "/hook/%2e%2e%2fadmin": true, "/hook/.%2e%2fadmin": true,
		"/hook/..;/admin": true, "/hook/..;a=b/admin": true, "/hook/..%3b/admin": true, "/hook/..%252fadmin": true, "/hook/%252e%252e/admin": true, "/hook%2f..": true,
		"/hook%2f..?q=1": true, `/hook/..\admin`: true,
		"/": false, "/api/projects/group%2Fname": false, "/@scope%2fpackage": false, "/v1..v2/x": false, "/..hidden/x": false, "/a%2f...%2fb": false,
		"/compare/main..next": false, "/search?q=/..%2f": false, "/?next=/../x": false, "/a/.%2fb": false,
	} {
		if got := whole.MatchString(path); got != want {
			t.Errorf("%s: %t", path, got)
		}
	}
}
