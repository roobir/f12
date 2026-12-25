// Writes the file with the licences: one list, and then every text once.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Said beside the licence files: Envoy's notice, and the licence of a package that comes without its text.
var alsoSaid = map[string]string{
	"Envoy":  "Envoy\nCopyright The Envoy Project Authors\n\nLicensed under Apache License 2.0.  See LICENSE for terms.",
	"wouter": "Released into the public domain under the Unlicense, https://unlicense.org",
}

func writeNotices(ctx context.Context, root string) error {
	all, err := parts(ctx, root)
	if err != nil {
		return err
	}
	text, err := notices(all)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, noticesFile), []byte(text), 0o644) //nolint:gosec // everybody may read it
}

func notices(all []part) (string, error) {
	var list, texts strings.Builder
	list.WriteString(noticesHead + "\n")
	var order []string
	users := map[string][]string{}
	for _, one := range all {
		fmt.Fprintf(&list, "- %s  %s\n", one, one.source)
		found := []string{alsoSaid[one.name]}
		for _, file := range one.files {
			text, err := os.ReadFile(file)
			if err != nil {
				return "", err
			}
			found = append(found, strings.TrimSpace(strings.ReplaceAll(string(text), "\r\n", "\n")))
		}
		found = slices.DeleteFunc(found, func(text string) bool { return text == "" })
		if len(found) == 0 {
			return "", fmt.Errorf("%s has no licence text; are the packages of web installed?", one)
		}
		for _, text := range found {
			if users[text] == nil {
				order = append(order, text)
			}
			if !slices.Contains(users[text], one.String()) {
				users[text] = append(users[text], one.String())
			}
		}
	}
	for _, text := range order {
		fmt.Fprintf(&texts, "\n%s\n%s\n%s\n\n%s\n", ruler, strings.Join(users[text], "\n"), ruler, text)
	}
	return list.String() + texts.String(), nil
}
