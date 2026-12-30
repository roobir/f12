// Nothing with a licence that asks for more than its text may slip in with a new dependency.
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEveryLicenceIsAllowed(t *testing.T) {
	all, err := parts(t.Context(), filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range all {
		if err := checkLicence(one); err != nil {
			t.Error(err)
		}
	}
}

func TestLicencesAreRecognised(t *testing.T) {
	for text, want := range map[string]string{
		"GNU AFFERO GENERAL PUBLIC LICENSE\n   Version 3, 19 November 2007":                          "AGPL",
		"GNU LESSER GENERAL PUBLIC LICENSE\n Version 3, 29 June 2007":                                "LGPL",
		"GNU GENERAL PUBLIC LICENSE\n Version 2, June 1991":                                          "GPL",
		"Business Source License 1.1":                                                                "BUSL",
		"Mozilla Public License Version 2.0\n... the GNU Affero General Public License, Version 3.0": "MPL-2.0",
		"All rights reserved.": "",
	} {
		if got := licenceOf(text); got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
	for _, name := range []string{"GPL-3.0-only", "SSPL-1.0", ""} {
		if checkLicence(part{name: "x", licence: name}) == nil {
			t.Errorf("%q was accepted", name)
		}
	}
}

// The licences inside Envoy belong to one version of it.
func TestEnvoyNoticesFitTheEngine(t *testing.T) {
	read := func(name string) string {
		text, err := os.ReadFile(filepath.Join("..", "..", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	version, _, _ := strings.Cut(strings.TrimPrefix(read("ENGINE"), "envoy-"), "-coraza-")
	if !strings.HasPrefix(read(envoyFile), "Envoy "+version+" contains") {
		t.Errorf("the notices are for another Envoy than %s; run: node scripts/envoy-notices.mjs", version)
	}
}
