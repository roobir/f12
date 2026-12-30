package machine

import (
	"io/fs"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/sys/unix"
)

// What F12 keeps on the disk.
const (
	Settings = "settings" // with their copies from before updates
	Attacks  = "attacks"  // what the attack filter found
	Figures  = "figures"  // over time
	Programs = "programs" // F12 itself, and the version before it as the way back
	Other    = "other"
)

// installed is where F12 is without a container image. An image is not part of the container's disk.
var installed = "/opt/f12"

// Part is a share of the disk, in bytes.
type Part struct {
	Name string `json:"name"`
	Size uint64 `json:"size"`
}

// programs only change when F12 starts again.
var programs = sync.OnceValue(func() uint64 { return sizeOf(installed) })

func readDisk(dir string) (*Space, []Part) {
	var s unix.Statfs_t
	if err := unix.Statfs(dir, &s); err != nil || s.Blocks == 0 {
		return nil, nil
	}
	size := unsigned(s.Bsize)
	// What only root may still fill is not free for F12.
	free := s.Bavail * size
	used := (s.Blocks - s.Bfree) * size
	sizes, own := partsOf(dir), uint64(0)
	sizes[Programs] += programs()
	parts := []Part{}
	for _, name := range []string{Settings, Attacks, Figures, Programs, Other} {
		own += sizes[name]
		if sizes[name] >= 1024 { // less is not worth a line
			parts = append(parts, Part{name, sizes[name]})
		}
	}
	return &Space{Used: used, Total: used + free, Own: own}, parts
}

// partsOf knows the files by their names, which packages store and launcher give them.
func partsOf(dir string) map[string]uint64 {
	out := map[string]uint64{}
	walk(dir, func(path string, size uint64) {
		first, _, _ := strings.Cut(strings.TrimPrefix(path, dir+string(filepath.Separator)), string(filepath.Separator))
		switch {
		case strings.HasPrefix(first, "f12.db"), first == "backups":
			out[Settings] += size
		case strings.HasPrefix(first, "events.db"):
			out[Attacks] += size
		case strings.HasPrefix(first, "history.db"):
			out[Figures] += size
		case first == "bin":
			out[Programs] += size
		default:
			out[Other] += size
		}
	})
	return out
}

// unsigned converts a size that is never negative. Its type differs between systems.
func unsigned[T uint32 | int32 | int64](n T) uint64 { return uint64(n) }

func sizeOf(dir string) (sum uint64) {
	walk(dir, func(_ string, size uint64) { sum += size })
	return sum
}

// walk visits the files in dir. One that disappears meanwhile does not matter.
func walk(dir string, do func(path string, size uint64)) {
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil //nolint:nilerr // see above
		}
		if info, err := d.Info(); err == nil {
			do(path, uint64(info.Size())) //nolint:gosec // never negative
		}
		return nil
	})
}
