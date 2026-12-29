package model

// Small helpers for checking settings.

import (
	"net/netip"
	"regexp"
)

func checkCIDRs(k checker, field string, cidrs []string) {
	for _, c := range cidrs {
		_, err := netip.ParsePrefix(c)
		k.check(err == nil, field, "%q is not a network such as 192.168.0.0/16", c)
	}
}

func compiles(expr string) bool { _, err := regexp.Compile(expr); return err == nil }
