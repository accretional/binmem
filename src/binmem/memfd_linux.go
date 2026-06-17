//go:build linux

package binmem

import (
	"fmt"

	"golang.org/x/sys/unix"
)

// writeMemfd creates an anonymous in-memory file via memfd_create(2) with the
// given flags, writes data into it, and rewinds the descriptor to offset 0 so
// the returned fd is immediately ready to read.
//
// See https://pkg.go.dev/golang.org/x/sys@v0.46.0/unix#MemfdCreate
// and https://man7.org/linux/man-pages/man2/memfd_create.2.html
func writeMemfd(name string, data []byte, flags MemfdFlags) (int, error) {
	fd, err := unix.MemfdCreate(name, int(flags))
	if err != nil {
		return -1, fmt.Errorf("binmem: memfd_create(%q, %#x): %w", name, uint(flags), err)
	}

	for off := 0; off < len(data); {
		n, werr := unix.Write(fd, data[off:])
		if werr != nil {
			if werr == unix.EINTR {
				continue // interrupted by a signal; retry the write
			}
			unix.Close(fd)
			return -1, fmt.Errorf("binmem: write memfd: %w", werr)
		}
		off += n
	}

	if _, err := unix.Seek(fd, 0, unix.SEEK_SET); err != nil {
		unix.Close(fd)
		return -1, fmt.Errorf("binmem: rewind memfd: %w", err)
	}
	return fd, nil
}

// immutableSeals make a memfd's contents permanent: no writes (F_SEAL_WRITE),
// no resizing (F_SEAL_GROW / F_SEAL_SHRINK), and no further seal changes
// (F_SEAL_SEAL).
const immutableSeals = unix.F_SEAL_SEAL | unix.F_SEAL_SHRINK | unix.F_SEAL_GROW | unix.F_SEAL_WRITE

// writeSealedMemfd creates a memfd (flags must include AllowSealing), writes
// data into it, then applies immutableSeals via fcntl(F_ADD_SEALS).
//
// See "File seals" in https://man7.org/linux/man-pages/man2/fcntl.2.html
func writeSealedMemfd(name string, data []byte, flags MemfdFlags) (int, error) {
	fd, err := writeMemfd(name, data, flags)
	if err != nil {
		return -1, err
	}
	if _, err := unix.FcntlInt(uintptr(fd), unix.F_ADD_SEALS, immutableSeals); err != nil {
		unix.Close(fd)
		return -1, fmt.Errorf("binmem: seal memfd (F_ADD_SEALS=%#x): %w", immutableSeals, err)
	}
	return fd, nil
}
