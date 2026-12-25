package app

// The commands for managing hosts.

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
)

func TestNodeCommands(t *testing.T) {
	c := Config{DataDir: t.TempDir()}
	c.Key = secrets.KeySource{Generated: c.DataDir + "/secrets.key"}
	node := func(args ...string) (string, error) {
		var out bytes.Buffer
		err := Node(t.Context(), c, args, &out)
		return out.String(), err
	}
	if _, err := node("list"); err == nil || !strings.Contains(err.Error(), "no F12 database") {
		t.Errorf("without a database: %v", err)
	}
	box, err := c.Key.Box()
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(t.Context(), c.DataDir, box)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	for _, args := range [][]string{{"token"}, {"token", "create"}, {"token", "create", "-name", "x"}, {"token", "create", "-name", "x", "-address", "y", "-ttl", "48h"}, {"revoke"}, {"list", "x"}} {
		if _, err := node(args...); !errors.Is(err, ErrUsage) {
			t.Errorf("%v: %v", args, err)
		}
	}
	if out, err := node("token", "create", "-name", "edge", "-address", "f12.test", "-group", "dmz"); err != nil || !strings.Contains(out, "f12join_") {
		t.Errorf("%q %v", out, err)
	}
	if codes, _ := st.JoinCodes(t.Context()); len(codes) != 1 || codes[0].Group != "dmz" {
		t.Errorf("codes %+v", codes)
	}
	if err := st.PutJoinCode(t.Context(), store.JoinCode{Name: "edge", Hash: "h", Group: "dmz", ExpiresAt: 1 << 40}); err != nil {
		t.Fatal(err)
	}
	if err := st.Join(t.Context(), "h", &store.Host{ID: "1"}); err != nil {
		t.Fatal(err)
	}
	if out, err := node("list"); err != nil || !strings.Contains(out, "edge") {
		t.Errorf("%q %v", out, err)
	}
	if _, err := node("revoke", "edge"); err != nil {
		t.Error(err)
	}
	if _, err := node("revoke", "edge"); err == nil {
		t.Error("a host was removed twice")
	}
	if log, _ := st.AuditLog(t.Context(), 10); len(log) != 2 {
		t.Errorf("audit log %+v", log)
	}
}
