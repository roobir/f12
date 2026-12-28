package blocklist

import (
	"net/netip"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func list(now time.Time, ranges ...string) List {
	l := List{}
	for _, r := range ranges {
		l.Add(netip.MustParsePrefix(r), now.Add(time.Hour).Unix())
	}
	return l
}

func TestRangesDoNotOverlap(t *testing.T) {
	now := time.Now()
	l := list(now, "198.51.100.7/32", "198.51.100.0/24", "203.0.113.9/32", "2001:db8::1/128", "2001:db8::/32", "192.0.2.1/32", "198.51.101.1/32")
	l.Add(netip.MustParsePrefix("192.0.2.2/32"), now.Unix())
	want := "[192.0.2.1/32 198.51.100.0/24 198.51.101.1/32 203.0.113.9/32 2001:db8::/32]"
	if got := l.Sorted().Ranges(now); strings.Join(asText(got), " ") != strings.Trim(want, "[]") {
		t.Errorf("got %v, want %s", got, want)
	}
	// The address outlives the network around it.
	l.Add(netip.MustParsePrefix("198.51.100.7/32"), now.Add(2*time.Hour).Unix())
	if got := l.Sorted().Ranges(now.Add(90 * time.Minute)); len(got) != 1 || got[0].String() != "198.51.100.7/32" {
		t.Errorf("later: %v", got)
	}
}

func asText(ranges []netip.Prefix) (out []string) {
	for _, r := range ranges {
		out = append(out, r.String())
	}
	return out
}

func TestLongestBlockCounts(t *testing.T) {
	l, p := List{}, netip.MustParsePrefix("192.0.2.1/32")
	l.Add(p, 20)
	l.Add(p, 10)
	if l[p] != 20 {
		t.Errorf("ends at %d", l[p])
	}
}

func TestEncoding(t *testing.T) {
	l := list(time.Now(), "192.0.2.1/32", "2001:db8::/32")
	got, err := Decode(l.Encode())
	if err != nil || !reflect.DeepEqual(got, l) {
		t.Errorf("%v %v", got, err)
	}
	for _, bad := range []string{"x 1\n", "192.0.2.1/32\n", "192.0.2.1/32 soon\n"} {
		if _, err := Decode([]byte(bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestKeeper(t *testing.T) {
	dir := t.TempDir()
	k, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	has := func(part string) bool {
		raw, err := os.ReadFile(File(dir))
		return err == nil && strings.Contains(string(raw), part)
	}
	if !has(`"ip_list":[]`) {
		t.Error("Envoy finds no file before the first list")
	}
	go k.Run(t.Context())
	k.Set(list(time.Now(), "192.0.2.1/32"))
	for end := time.Now().Add(5 * time.Second); !has(`{"address_prefix":"192.0.2.1","prefix_len":32}`); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the file does not follow the list")
		}
	}
	if again, err := Open(dir); err != nil || len(again.list) != 1 || !has("192.0.2.1") {
		t.Errorf("a restart loses the list: %v", err)
	}
	if err := os.WriteFile(k.state(), []byte("damaged"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir); err != nil {
		t.Errorf("a damaged list stops F12: %v", err)
	}
}

func TestKeeperSavesAgainAfterAFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		k, err := Open(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(k.state(), 0o700); err != nil { // a file cannot take its place
			t.Fatal(err)
		}
		go k.Run(t.Context())
		k.Set(list(time.Now().Add(time.Hour), "192.0.2.1/32"))
		synctest.Wait()
		if err := os.Remove(k.state()); err != nil {
			t.Fatal(err)
		}
		time.Sleep(every + time.Second)
		if raw, err := os.ReadFile(k.state()); err != nil || !strings.Contains(string(raw), "192.0.2.1") {
			t.Errorf("the next start would not know the list: %v", err)
		}
	})
}
