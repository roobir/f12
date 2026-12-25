package release

import (
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func version(t *testing.T, s string) Version {
	t.Helper()
	v, err := ParseVersion(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestParseVersion(t *testing.T) {
	for _, bad := range []string{"", "1", "1.2", "v1.2.3", "01.2.3", "1.2.3+build", "1.2.3/../../x", "latest", "1.2.3 "} {
		if _, err := ParseVersion(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	if version(t, "1.3.0-rc.1").Compare(version(t, "1.3.0")) >= 0 || version(t, "1.10.0").Compare(version(t, "1.9.0")) <= 0 {
		t.Error("versions sort in the wrong order")
	}
}

func TestVerify(t *testing.T) {
	pub, key, _ := ed25519.GenerateKey(nil)
	other, _, _ := ed25519.GenerateKey(nil)
	raw, _ := json.Marshal(Manifest{Product: Product, Version: "1.2.3"})
	sig := Sign(raw, key)
	if m, err := Verify(raw, sig+"\n", []ed25519.PublicKey{other, pub}); err != nil || m.Version != "1.2.3" {
		t.Errorf("a good signature: %v", err)
	}
	foreign, _ := json.Marshal(Manifest{Product: "crs", Version: "1.2.3"})
	for name, c := range map[string]struct {
		raw  []byte
		sig  string
		keys []ed25519.PublicKey
	}{
		"changed manifest":  {append(raw, ' '), sig, []ed25519.PublicKey{pub}},
		"wrong key":         {raw, sig, []ed25519.PublicKey{other}},
		"no trusted keys":   {raw, sig, nil},
		"garbage signature": {raw, "!", []ed25519.PublicKey{pub}},
		"without context":   {raw, strings.Repeat("A", 86) + "==", []ed25519.PublicKey{pub}},
		"other product":     {foreign, Sign(foreign, key), []ed25519.PublicKey{pub}},
	} {
		if _, err := Verify(c.raw, c.sig, c.keys); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestAdmit(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	offer := func(v, engine string, expires time.Time) *Manifest {
		return &Manifest{Version: v, Engine: engine, Expires: expires, Artifacts: map[string]Artifact{"linux/arm64": {File: "f"}}}
	}
	later := now.Add(time.Hour)
	for _, c := range []struct {
		name, image, running string
		offer                *Manifest
		ok, image2           bool // image2: refused because a new image is needed
	}{
		{"patch", "1.4.0", "1.4.2", offer("1.4.3", "e1", later), true, false},
		{"minor", "1.4.0", "1.4.2", offer("1.5.0", "e1", later), true, false},
		{"major", "1.4.0", "1.4.2", offer("2.0.0", "e1", later), false, true},
		{"minor before 1.0", "0.4.0", "0.4.0", offer("0.5.0", "e1", later), false, true},
		{"patch before 1.0", "0.4.0", "0.4.0", offer("0.4.1", "e1", later), true, false},
		{"other engine", "1.4.0", "1.4.0", offer("1.4.1", "e2", later), false, true},
		{"downgrade", "1.4.0", "1.4.2", offer("1.4.1", "e1", later), false, false},
		{"same version", "1.4.0", "1.4.2", offer("1.4.2", "e1", later), false, false},
		{"expired", "1.4.0", "1.4.2", offer("1.4.3", "e1", now.Add(-time.Hour)), false, false},
	} {
		in := Installation{Image: version(t, c.image), Running: version(t, c.running), Engine: "e1", Platform: "linux/arm64"}
		_, err := in.Admit(c.offer, now)
		if (err == nil) != c.ok || errors.Is(err, ErrNeedsImage) != c.image2 {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	in := Installation{Image: version(t, "1.4.0"), Running: version(t, "1.4.0"), Engine: "e1", Platform: "linux/riscv64"}
	if _, err := in.Admit(offer("1.4.1", "e1", later), now); err == nil {
		t.Error("a release without a binary for this platform was admitted")
	}
}
