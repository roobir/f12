package api

import (
	"net/http"
	"strings"
	"testing"
)

func TestSyslogSettings(t *testing.T) {
	r := newRig(t)
	r.setUp()
	if out := r.expect(http.StatusOK, "GET", "/api/v1/syslog", ""); !strings.Contains(out, `"enabled":false`) || !strings.Contains(out, `"requests":false`) {
		t.Error(out)
	}
	const body = `{"enabled":true,"host":"127.0.0.1","port":1,"protocol":"tcp","format":"json","requests":true}`
	r.expect(http.StatusBadGateway, "POST", "/api/v1/syslog/test", body)
	r.expect(http.StatusUnprocessableEntity, "PUT", "/api/v1/syslog", strings.Replace(body, "tcp", "x", 1))
	r.expect(http.StatusNoContent, "PUT", "/api/v1/syslog", body)
	if out := r.expect(http.StatusOK, "GET", "/api/v1/syslog", ""); !strings.Contains(out, `"requests":true`) {
		t.Error(out)
	}
	if out := r.expect(http.StatusOK, "GET", "/api/v1/audit", ""); !strings.Contains(out, "tcp to 127.0.0.1") {
		t.Error(out)
	}
}
