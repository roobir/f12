// Package blocklist keeps the addresses that must not reach any site, and hands them to the Envoy
// on this host as a file. Envoy checks the list itself, so requests wait for nobody, and the list
// keeps working while F12 is away.
package blocklist

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Max is how many ranges Envoy gets. Its own limit is 262,144 for IPv4 and for IPv6.
const Max = 200_000

// List holds the end of each block in Unix seconds, so that blocks end without news from anyone.
type List map[netip.Prefix]int64

// Add blocks a range. The longest block of a range counts.
func (l List) Add(p netip.Prefix, until int64) { l[p] = max(l[p], until) }

// block is one entry of a list.
type block struct {
	network netip.Prefix
	until   int64
}

// Sorted is a list in the order that Ranges needs. Sorting is the slow part, and F12 looks at the list all the time,
// so whoever keeps a list keeps this as well.
type Sorted []block

// Sorted sorts the list.
func (l List) Sorted() Sorted {
	out := make(Sorted, 0, len(l))
	for p, until := range l {
		out = append(out, block{p, until})
	}
	slices.SortFunc(out, func(a, b block) int { return a.network.Compare(b.network) })
	return out
}

// Ranges returns what is blocked now: sorted, and without ranges that lie inside another one.
func (s Sorted) Ranges(now time.Time) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(s))
	for _, b := range s {
		if b.until <= now.Unix() {
			continue
		}
		// A range sorts right before everything inside it.
		if n := len(out); n > 0 && out[n-1].Contains(b.network.Addr()) {
			continue
		}
		out = append(out, b.network)
	}
	return out
}

// Encode writes one range with its end per line. Equal lists give equal bytes.
func (l List) Encode() []byte { return l.Sorted().encode() }

func (s Sorted) encode() []byte {
	var out bytes.Buffer
	for _, b := range s {
		fmt.Fprintf(&out, "%s %d\n", b.network, b.until)
	}
	return out.Bytes()
}

// Decode is the reverse of Encode.
func Decode(raw []byte) (List, error) {
	out := List{}
	for lines := bufio.NewScanner(bytes.NewReader(raw)); lines.Scan(); {
		text, end, _ := strings.Cut(lines.Text(), " ")
		p, err := netip.ParsePrefix(text)
		if err != nil {
			return nil, fmt.Errorf("read the list of blocked addresses: %w", err)
		}
		until, err := strconv.ParseInt(end, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("read the list of blocked addresses: %w", err)
		}
		out.Add(p, until)
	}
	return out, nil
}

// forEnvoy is the file that Envoy's IP tagging filter reads.
func forEnvoy(ranges []netip.Prefix) ([]byte, error) {
	type cidr struct {
		Address string `json:"address_prefix"`
		Bits    int    `json:"prefix_len"`
	}
	type tag struct {
		Name string `json:"ip_tag_name"`
		List []cidr `json:"ip_list"`
	}
	list := make([]cidr, 0, len(ranges))
	for _, p := range ranges {
		list = append(list, cidr{p.Addr().String(), p.Bits()})
	}
	return json.Marshal(map[string][]tag{"ip_tags": {{Name: "blocked", List: list}}})
}
