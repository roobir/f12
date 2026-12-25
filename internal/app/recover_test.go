package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
)

func TestResetPassword(t *testing.T) {
	dir := t.TempDir()
	c := Config{DataDir: dir, Key: secrets.KeySource{Generated: filepath.Join(dir, "secrets.key")}}
	var out strings.Builder
	if err := ResetPassword(t.Context(), c, "anna", &out); err == nil {
		t.Error("a missing database was accepted")
	}
	if left, _ := os.ReadDir(dir); len(left) > 0 {
		t.Errorf("a failed reset created %v", left)
	}
	box, err := c.Key.Box()
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(t.Context(), dir, box) // stays open, like in a running F12
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.CreateFirstUser(t.Context(), store.User{ID: "a", Name: "anna", Password: auth.Hash("forgotten"), Role: auth.RoleAdmin}); err != nil {
		t.Fatal(err)
	}
	if err := st.EnableSecondFactor(t.Context(), "a", store.SecondFactor{Secret: []byte("lost phone"), Recovery: []string{"hash"}}, ""); err != nil {
		t.Fatal(err)
	}
	if err := ResetPassword(t.Context(), c, "ben", &out); err == nil {
		t.Error("an unknown user was accepted")
	}
	if err := ResetPassword(t.Context(), c, " Anna ", &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if u, err := auth.CheckUser(t.Context(), st, "anna", lines[len(lines)-1]); err != nil || u.TemporaryUntil == 0 || u.SecondFactor {
		t.Errorf("signing in with %q: %+v %v", out.String(), u, err)
	}
}
