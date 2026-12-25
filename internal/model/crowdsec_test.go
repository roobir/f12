package model

import (
	"strings"
	"testing"
)

func TestCrowdSecSettings(t *testing.T) {
	for _, c := range []struct {
		settings *CrowdSec
		want     string
	}{
		{nil, ""},
		{&CrowdSec{URL: "unfinished"}, ""}, // off
		{&CrowdSec{Mode: CrowdSecBlock, URL: "http://crowdsec:8080", NeverBlock: []string{"10.0.0.0/8"}}, ""},
		{&CrowdSec{Mode: CrowdSecWatch, URL: "https://crowdsec.test/lapi/"}, ""},
		{&CrowdSec{Mode: "other", URL: "http://crowdsec:8080"}, "unknown way"},
		{&CrowdSec{Mode: CrowdSecBlock, URL: "crowdsec:8080"}, "address of CrowdSec"},
		{&CrowdSec{Mode: CrowdSecBlock, URL: "http://user:pw@crowdsec:8080"}, "address of CrowdSec"},
		{&CrowdSec{Mode: CrowdSecBlock, URL: "http://crowdsec:8080", NeverBlock: []string{"10.0.0.1"}}, "not a network"},
	} {
		err := (&Config{Settings: Settings{CrowdSec: c.settings}}).Validate()
		if (c.want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: want %q, got %v", c.settings, c.want, err)
		}
	}
}
