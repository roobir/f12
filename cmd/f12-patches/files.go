package main

// Reading what is known already, and writing the result.

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"

	"github.com/roobir/f12/internal/patch"
)

// known returns the numbers that patches have already, and the first free one.
func known() (numbers map[string]int, next int, err error) {
	numbers, next = map[string]int{}, 1
	raw, err := os.ReadFile(catalogueFile)
	if errors.Is(err, os.ErrNotExist) {
		return numbers, next, nil
	} else if err != nil {
		return nil, 0, err
	}
	var c patch.Catalogue
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, 0, err
	}
	for _, p := range c.Patches {
		numbers[p.ID], next = p.Number, max(next, p.Number+1)
	}
	return numbers, next, nil
}

func write(path string, v any) error {
	var out bytes.Buffer
	e := json.NewEncoder(&out)
	e.SetEscapeHTML(false)
	e.SetIndent("", " ")
	if err := e.Encode(v); err != nil {
		return err
	}
	return os.WriteFile(path, out.Bytes(), 0o644) //nolint:gosec // a source file
}
