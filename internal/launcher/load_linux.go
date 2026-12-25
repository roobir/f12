package launcher

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/sys/unix"
)

// load returns a path to run b from. An installed binary is copied into sealed memory while its
// digest is computed, so what was checked is exactly what runs. Call done once it has started.
func load(b binary) (path string, done func(), err error) {
	if b.fromImage {
		return b.path, func() {}, nil
	}
	from, err := os.Open(b.path)
	if err != nil {
		return "", nil, errors.Join(errDamaged, err)
	}
	defer from.Close()
	memory, err := executableMemory()
	if err != nil {
		return "", nil, fmt.Errorf("this system does not allow running updates: %w", err)
	}
	h := sha256.New()
	if _, err = io.Copy(io.MultiWriter(memory, h), from); err == nil && hex.EncodeToString(h.Sum(nil)) != b.sha256 {
		err = fmt.Errorf("%w: %s does not match its signed manifest", errDamaged, b.path)
	}
	if err == nil {
		_, err = unix.FcntlInt(memory.Fd(), unix.F_ADD_SEALS, unix.F_SEAL_WRITE|unix.F_SEAL_GROW|unix.F_SEAL_SHRINK|unix.F_SEAL_SEAL)
	}
	if err != nil {
		return "", nil, errors.Join(err, memory.Close())
	}
	return fmt.Sprintf("/proc/self/fd/%d", memory.Fd()), func() { memory.Close() }, nil
}

func executableMemory() (*os.File, error) {
	const flags = unix.MFD_CLOEXEC | unix.MFD_ALLOW_SEALING
	fd, err := unix.MemfdCreate("f12", flags|unix.MFD_EXEC)
	if errors.Is(err, unix.EINVAL) { // kernels before 6.3 do not know MFD_EXEC and always allow it
		fd, err = unix.MemfdCreate("f12", flags)
	}
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), "f12"), nil
}

// MountedNoExec reports whether the administrator forbids running programs from dir. Running
// from memory would get around that, so the launcher has to respect it explicitly.
func MountedNoExec(dir string) bool {
	var s unix.Statfs_t
	return unix.Statfs(dir, &s) == nil && s.Flags&unix.ST_NOEXEC != 0
}
