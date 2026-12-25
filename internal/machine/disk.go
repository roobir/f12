package machine

import (
	"io/fs"
	"path/filepath"

	"golang.org/x/sys/unix"
)

func readDisk(dir string) *Space {
	var s unix.Statfs_t
	if err := unix.Statfs(dir, &s); err != nil || s.Blocks == 0 {
		return nil
	}
	size := unsigned(s.Bsize)
	// What only root may still fill is not free for F12.
	free := s.Bavail * size
	used := (s.Blocks - s.Bfree) * size
	return &Space{Used: used, Total: used + free, Own: sizeOf(dir)}
}

// unsigned converts a size that is never negative. Its type differs between systems.
func unsigned[T uint32 | int32 | int64](n T) uint64 { return uint64(n) }

// sizeOf adds up the files in dir. One that disappears meanwhile does not matter.
func sizeOf(dir string) (sum uint64) {
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil //nolint:nilerr // see above
		}
		if info, err := d.Info(); err == nil {
			sum += uint64(info.Size()) //nolint:gosec // never negative
		}
		return nil
	})
	return sum
}
