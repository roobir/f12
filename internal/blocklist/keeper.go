package blocklist

// The list of one host, on its disk.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

const (
	dirName   = "blocklist"      // Envoy watches it, so it holds nothing but the file
	fileName  = "addresses.json" // for Envoy
	stateName = "blocklist.txt"  // for F12 after a restart, with the end of each block
	every     = 10 * time.Second // how late a block may end
)

// File is what Envoy reads. The settings name it, so it is the same on every host.
func File(runDir string) string { return filepath.Join(runDir, dirName, fileName) }

// Keeper writes the file whenever the blocked ranges change.
type Keeper struct {
	runDir  string
	changed chan struct{}

	mu      sync.Mutex
	list    List
	written []netip.Prefix
}

// Open continues with the list from before a restart. The file exists afterwards, because Envoy
// refuses settings that name a missing one.
func Open(runDir string) (*Keeper, error) {
	k := &Keeper{runDir: runDir, changed: make(chan struct{}, 1), list: List{}}
	if err := os.MkdirAll(filepath.Dir(File(runDir)), 0o700); err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(k.state())
	if err == nil {
		if k.list, err = Decode(raw); err != nil {
			slog.Warn("starting with an empty list of blocked addresses", "err", err)
			k.list = List{}
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return k, k.write()
}

func (k *Keeper) state() string { return filepath.Join(k.runDir, stateName) }

// Set replaces the list. Run writes it.
func (k *Keeper) Set(l List) {
	k.mu.Lock()
	k.list = l
	k.mu.Unlock()
	select {
	case k.changed <- struct{}{}:
	default: // Run has not taken the previous change yet and will find this one
	}
}

// Run writes changes, and ends blocks, until ctx ends.
func (k *Keeper) Run(ctx context.Context) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	unsaved := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-k.changed:
			unsaved = true
		}
		var err error
		if unsaved {
			err = k.save()
			unsaved = err != nil // a full disk, for example; the next round tries again
		}
		if err := errors.Join(err, k.write()); err != nil {
			slog.Error("the proxy did not get the new list of blocked addresses", "err", err)
		}
	}
}

// save remembers the list for the next start.
func (k *Keeper) save() error {
	k.mu.Lock()
	raw := k.list.Encode()
	k.mu.Unlock()
	return k.replace(k.state(), raw)
}

// write gives Envoy the ranges that are blocked now, if they are not the ones it has.
func (k *Keeper) write() error {
	k.mu.Lock()
	ranges := k.list.Ranges(time.Now())
	k.mu.Unlock()
	found := len(ranges)
	ranges = ranges[:min(found, Max)]
	if k.written != nil && slices.Equal(ranges, k.written) {
		return nil
	}
	if found > Max {
		slog.Warn("the list of blocked addresses is too long; the rest is not blocked", "ranges", found, "blocked", Max)
	}
	raw, err := forEnvoy(ranges)
	if err != nil {
		return err
	}
	if err := k.replace(File(k.runDir), raw); err != nil {
		return err
	}
	k.written = ranges
	return nil
}

// replace never leaves half a file. Envoy looks whenever something is moved into the directory of
// its file, so the new one is prepared elsewhere.
func (k *Keeper) replace(path string, raw []byte) error {
	next := filepath.Join(k.runDir, stateName+".new")
	if err := os.WriteFile(next, raw, 0o600); err != nil {
		return fmt.Errorf("store blocked addresses: %w", err)
	}
	return os.Rename(next, path)
}
