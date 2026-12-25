package auth

// One-time codes against the examples in RFC 6238, and what makes them acceptable.

import (
	"strings"
	"testing"
	"time"
)

func TestCodesOfTheStandard(t *testing.T) {
	secret := []byte("12345678901234567890")
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 1111111111: "050471", 1234567890: "005924", 2000000000: "279037", 20000000000: "353130"} {
		if got := codeAt(secret, at/codePeriod); got != want {
			t.Errorf("at %d: %s instead of %s", at, got, want)
		}
	}
}

func TestClocksMayDifferByOneStep(t *testing.T) {
	secret, now := []byte("12345678901234567890"), time.Unix(1_000_000_000, 0)
	step := now.Unix() / codePeriod
	for off, want := range map[int64]bool{-2: false, -1: true, 0: true, 1: true, 2: false} {
		if got, ok := stepOf(secret, codeAt(secret, step+off), now); ok != want || (ok && got != step+off) {
			t.Errorf("%d steps off: %d %v", off, got, ok)
		}
	}
	if _, ok := stepOf(secret, "", now); ok {
		t.Error("an empty code was accepted")
	}
}

func TestSettingUpAnApp(t *testing.T) {
	secret, address := NewCodeSecret("anna@f12.test")
	if !strings.HasPrefix(address, "otpauth://totp/F12:anna@f12.test?") || !strings.HasSuffix(address, secret) || len(secret) != 32 {
		t.Errorf("address %q", address)
	}
	raw, err := codeEncoding.DecodeString(secret)
	if err != nil {
		t.Fatal(err)
	}
	code := codeAt(raw, time.Now().Unix()/codePeriod)
	f, codes, err := NewSecondFactor(secret, code[:3]+" "+code[3:])
	if err != nil || f.Step == 0 || len(codes) != recoveryCodes || len(f.Recovery) != recoveryCodes {
		t.Fatalf("%+v %v %v", f, codes, err)
	}
	if TokenHash(compact(" "+strings.ToLower(codes[0]))) != f.Recovery[0] {
		t.Error("a recovery code typed in lower case does not match")
	}
	if _, _, err := NewSecondFactor("AAAA", code); err == nil {
		t.Error("a short secret was accepted")
	}
}
