package auth

import (
	"encoding/base64"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestPasswords(t *testing.T) {
	h := Hash("a good password")
	if !Verify("a good password", h) || Verify("a bad password", h) || Verify("", "garbage") {
		t.Error("password check is wrong")
	}
	if h == Hash("a good password") {
		t.Error("two hashes of one password are equal: the salt is missing")
	}
	if CheckPassword("elevenchars") == nil || CheckPassword("twelve chars") != nil {
		t.Error("the length rule is wrong")
	}
}

// Otherwise the time of an answer tells which names exist.
func TestDecoyTakesTheSameWork(t *testing.T) {
	parts, real := strings.Split(decoy, "$"), strings.Split(Hash("a good password"), "$")
	if len(parts) != 3 || len(parts[1]) != len(real[1]) || len(parts[2]) != len(real[2]) {
		t.Fatalf("%q does not look like a hash", decoy)
	}
	for _, part := range parts[1:] {
		if _, err := base64.RawStdEncoding.DecodeString(part); err != nil {
			t.Errorf("Verify would give up before it does the work: %v", err)
		}
	}
	if Verify("a good password", decoy) {
		t.Error("a password fits the decoy")
	}
}

func TestRolesAreOrdered(t *testing.T) {
	if !Allows(RoleAdmin, RoleReader) || Allows(RoleReader, RoleOperator) || Allows("", RoleReader) || Allows("root", RoleReader) {
		t.Error("role order is wrong")
	}
}

func TestLimiter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := NewLimiter()
		for range freeAttempts {
			if l.Attempt("ip") != 0 {
				t.Error("typing mistakes are punished too early")
			}
		}
		time.Sleep(time.Second / 2) // checking takes time
		l.Failed("ip")
		w := l.Attempt("ip", "name")
		if w != time.Second {
			t.Errorf("first wait %s", w)
		}
		for range 20 {
			time.Sleep(w)
			if l.Attempt("ip") != 0 {
				t.Fatal("the wait does not end")
			}
			w = l.Attempt("ip")
		}
		if w != maxWait {
			t.Errorf("longest wait %s", w)
		}
		l.Succeeded("ip")
		if l.Attempt("ip") != 0 {
			t.Error("a successful sign-in did not clear the history")
		}
	})
}

func TestManyGuessesAtOnce(t *testing.T) {
	l := NewLimiter()
	var through atomic.Int32
	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() {
			if l.Attempt("name") == 0 {
				through.Add(1)
			}
		})
	}
	wg.Wait()
	if n := through.Load(); n != freeAttempts {
		t.Errorf("%d guesses got through before the first wait", n)
	}
}
