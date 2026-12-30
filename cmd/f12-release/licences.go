// Which licences F12 may ship. A new dependency under another one stops the tests, and a person decides.
package main

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

// allowed can be shipped inside a program under the MIT licence, with their texts in the notices.
var allowed = []string{"MIT", "Apache-2.0", "BSD-2-Clause", "BSD-3-Clause", "ISC", "0BSD", "Unlicense", "OFL-1.1", "MPL-2.0"}

// known recognises a licence by words that only its own text has. The order matters: the text of the MPL names the GNU licences.
var known = []struct {
	name string
	text *regexp.Regexp
}{
	{"MPL-2.0", regexp.MustCompile(`(?i)^.{0,120}mozilla public license,? version 2\.0`)},
	{"AGPL", regexp.MustCompile(`(?i)gnu affero general public license\s+version 3`)},
	{"LGPL", regexp.MustCompile(`(?i)gnu (lesser|library) general public license\s+version [23]`)},
	{"GPL", regexp.MustCompile(`(?i)gnu general public license\s+version [23]`)},
	{"SSPL", regexp.MustCompile(`(?i)server side public license`)},
	{"BUSL", regexp.MustCompile(`(?i)business source license`)},
	{"Commons-Clause", regexp.MustCompile(`(?i)commons clause`)},
	{"Apache-2.0", regexp.MustCompile(`(?i)apache license,? version 2\.0`)},
	{"ISC", regexp.MustCompile(`(?i)permission to use, copy, modify, and(/or)? distribute this software`)},
	{"MIT", regexp.MustCompile(`(?i)permission is hereby granted, free of charge, to any person obtaining a copy`)},
	{"BSD-3-Clause", regexp.MustCompile(`(?i)neither the names? of|names? of (its|the) contributors`)},
	{"BSD-2-Clause", regexp.MustCompile(`(?i)redistribution and use in source and binary forms`)},
}

var spaces = regexp.MustCompile(`\s+`)

// licenceOf names the licence of a text, or nothing when it knows none.
func licenceOf(text string) string {
	text = spaces.ReplaceAllString(text, " ")
	for _, one := range known {
		if one.text.MatchString(text) {
			return one.name
		}
	}
	return ""
}

// checkLicence says why a part may not be shipped. Only LICENSE and COPYING count; other files add notices to them.
func checkLicence(p part) error {
	names := []string{p.licence}
	if p.licence == "" {
		names = nil
		for _, file := range p.files {
			base := strings.ToUpper(file[strings.LastIndex(file, "/")+1:])
			if plain, _, _ := strings.Cut(base, "."); plain != "LICENSE" && plain != "LICENCE" && plain != "COPYING" {
				continue
			}
			text, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			names = append(names, licenceOf(string(text)))
		}
	}
	if len(names) == 0 {
		return fmt.Errorf("%s has no licence file", p)
	}
	for _, name := range names {
		if !slices.Contains(allowed, name) {
			return fmt.Errorf("%s has the licence %q, which nobody has allowed yet; see cmd/f12-release/licences.go", p, name)
		}
	}
	return nil
}
