//go:build !linux

package launcher

import (
	"errors"
	"fmt"
)

// load exists so that the trial logic can be developed and tested outside Linux. F12 only ships
// as Linux containers, where load_linux.go runs updates from sealed memory.
func load(b binary) (path string, done func(), err error) {
	if !b.fromImage {
		if sum, err := hashFile(b.path); err != nil {
			return "", nil, errors.Join(errDamaged, err)
		} else if sum != b.sha256 {
			return "", nil, fmt.Errorf("%w: %s does not match its signed manifest", errDamaged, b.path)
		}
	}
	return b.path, func() {}, nil
}

// MountedNoExec is only meaningful on Linux.
func MountedNoExec(string) bool { return false }
