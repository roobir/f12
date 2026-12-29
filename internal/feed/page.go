package feed

// One page of the list.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
)

// page adds the releases of one page, and returns the address of the page after it.
func (f *Feed) page(ctx context.Context, address string, out []Release) (all []Release, next string, err error) {
	ctx, cancel := context.WithTimeout(ctx, documentTimeout)
	defer cancel()
	res, err := f.get(ctx, address)
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxDocument))
	if err != nil {
		return nil, "", err
	}
	var entries []struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Assets     []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, "", fmt.Errorf("the release list is not valid: %w", err)
	}
	for _, e := range entries {
		if e.Draft || e.Prerelease {
			continue
		}
		r := Release{e.Tag, map[string]string{}}
		for _, a := range e.Assets {
			r.Assets[a.Name] = a.URL
		}
		out = append(out, r)
	}
	if m := nextPage.FindStringSubmatch(res.Header.Get("Link")); m != nil {
		next = m[1]
	}
	return out, next, nil
}
