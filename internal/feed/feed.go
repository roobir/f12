// Package feed reads the list of releases: GitHub's, or a mirror with the same JSON. The server is
// not trusted; whoever uses a file from here checks its signature.
package feed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Default lists the public releases.
const Default = "https://api.github.com/repos/roobir/f12/releases?per_page=100"

const (
	// Hourly is how old the list may be when nobody asks. GitHub allows 60 anonymous requests per hour and address.
	Hourly = time.Hour
	// Asked is how old it may be when a person asks.
	Asked = time.Minute

	maxDocument     = 16 << 20
	documentTimeout = 30 * time.Second
)

// Release is one published entry.
type Release struct {
	Tag    string
	Assets map[string]string // file name to address
}

// Feed is one source.
type Feed struct {
	url  string
	http *http.Client

	mu   sync.Mutex
	list []Release
	read time.Time
}

// New creates a feed for the address of a list.
func New(url string) *Feed { return &Feed{url: url, http: &http.Client{}} }

// Releases returns everything that is published, without drafts and previews. It reads the
// list again if that is older than maxAge.
func (f *Feed) Releases(ctx context.Context, maxAge time.Duration) ([]Release, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.list != nil && time.Since(f.read) < maxAge {
		return f.list, nil
	}
	raw, err := f.Document(ctx, f.url)
	if err != nil {
		return nil, err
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
		return nil, fmt.Errorf("the release list is not valid: %w", err)
	}
	out := []Release{}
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
	f.list, f.read = out, time.Now()
	return out, nil
}

// Document fetches a small file completely.
func (f *Feed) Document(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, documentTimeout)
	defer cancel()
	body, err := f.Open(ctx, url)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	return io.ReadAll(io.LimitReader(body, maxDocument))
}

// Open starts a download; the caller closes it.
func (f *Feed) Open(ctx context.Context, url string) (io.ReadCloser, error) {
	if url == "" {
		return nil, errors.New("the release has no such file")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "f12")
	res, err := f.http.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("%s answered %s", req.URL.Host, res.Status)
	}
	return res.Body, nil
}
