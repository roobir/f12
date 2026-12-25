package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
)

func TestDatabaseSettings(t *testing.T) {
	file := filepath.Join(t.TempDir(), "password")
	write := func(text string) {
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("one\n")
	t.Setenv("F12_DATABASE_PASSWORD_FILE", file)
	good := Config{Mode: ModeControl, Database: store.Postgres{URL: "postgres://f12@db/f12", Password: databasePassword}, Key: secrets.KeySource{Value: "k"}}
	if err := good.checkDatabase(); err != nil {
		t.Error(err)
	}
	write("two\r\n")
	if p, err := databasePassword(); p != "two" || err != nil {
		t.Errorf("a changed file: %q %v", p, err)
	}
	aio, keyless := good, good
	aio.Mode, keyless.Key = ModeAIO, secrets.KeySource{Generated: "secrets.key"}
	for want, c := range map[string]Config{"control-plane": aio, "same encryption key": keyless} {
		if err := c.checkDatabase(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
	t.Setenv("F12_DATABASE_PASSWORD", "three")
	if err := good.checkDatabase(); err == nil || !strings.Contains(err.Error(), "not both") {
		t.Errorf("two passwords: %v", err)
	}
}
