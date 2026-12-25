package launcher

import (
	"os"
	"path/filepath"
	"syscall"
)

// Exec replaces this process with the active f12 version, without changing any state.
func Exec(opt Options, args []string) error {
	l, err := New(opt)
	if err != nil {
		return err
	}
	path, done, err := load(l.choose())
	if err != nil {
		return err
	}
	defer done()
	return syscall.Exec(path, append([]string{"f12"}, args...), opt.Env) //nolint:gosec // a verified binary or the one in the image
}

// Reset forgets every installed update. The next start uses the version in the image.
func Reset(binDir string) error {
	installed, err := filepath.Glob(filepath.Join(binDir, filePrefix+"*"))
	if err != nil {
		return err
	}
	for _, path := range append(installed, filepath.Join(binDir, linkName), filepath.Join(binDir, "state.json")) {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}
