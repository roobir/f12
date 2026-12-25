package api

// The hosts endpoints: list, invite and remove.

import (
	"net/http"
	"strings"
	"testing"
)

func TestHosts(t *testing.T) {
	r := newRig(t)
	r.setUp()
	if out := r.expect(http.StatusOK, "GET", "/api/v1/hosts", ""); !strings.Contains(out, `"local":true`) {
		t.Errorf("the host itself is missing: %s", out)
	}
	r.expect(http.StatusBadRequest, "POST", "/api/v1/hosts", `{"name":"Not Good","group":"dmz","address":"f12.test"}`)
	out := r.expect(http.StatusOK, "POST", "/api/v1/hosts", `{"name":"edge","group":"dmz","address":"f12.test"}`)
	if !strings.Contains(out, "f12join_") {
		t.Errorf("no code: %s", out)
	}
	list := r.expect(http.StatusOK, "GET", "/api/v1/hosts", "")
	if !strings.Contains(list, `"invited":[{"name":"edge"`) || strings.Contains(list, "f12join_") {
		t.Errorf("invited hosts: %s", list)
	}
	r.expect(http.StatusNotFound, "DELETE", "/api/v1/hosts/none", "")
	r.expect(http.StatusConflict, "PUT", "/api/v1/hosts/local/standby", `{"on":true}`) // it is the only one
	r.expect(http.StatusNoContent, "PUT", "/api/v1/hosts/local/standby", `{"on":false}`)
	if out := r.expect(http.StatusOK, "GET", "/api/v1/audit", ""); !strings.Contains(out, "edge in group dmz") || strings.Contains(out, "f12join_") {
		t.Errorf("audit log: %s", out)
	}
}
