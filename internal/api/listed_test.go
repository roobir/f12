package api

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/store"
)

func TestListedVisitors(t *testing.T) {
	r := newRig(t)
	r.setUp()
	now := time.Now().UnixMilli()
	const id = "1b4e28ba-2fa1-41d2-883f-0016d3cca427"
	if err := r.api.Store.AddListed(t.Context(), []store.Listed{{Site: "s", Client: "192.0.2.1", Blocked: 2, First: now, Last: now, Requests: []store.ListedRequest{{At: now, Request: id, Path: "/x"}}}}); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		"visitors?address=::ffff:192.0.2.1":         `"blocked":2`,
		"visitors?offset=1":                         `[]`,
		"requests?site=s&address=192.0.2.1":         `"path":"/x"`,
		"request/" + id:                             `"client":"192.0.2.1"`,
		"request/" + strings.ToUpper(id[:35]) + "8": `[]`,
		"address?address=192.0.2.1":                 `"listed":false`,
		"counts":                                    `"site":"s"`,
	} {
		if got := r.expect(http.StatusOK, "GET", "/api/v1/crowdsec/"+path, ""); !strings.Contains(got, want) {
			t.Errorf("%s: %s", path, got)
		}
	}
	for _, path := range []string{"visitors?address=home", "visitors?offset=-1", "request/x", "address"} {
		r.expect(http.StatusBadRequest, "GET", "/api/v1/crowdsec/"+path, "")
	}
}
