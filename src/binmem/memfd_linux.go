//go:build linux

package binmem

import (
	"fmt"

	"golang.org/x/sys/unix"
)

// writeMemfd creates an anonymous in-memory file via memfd_create(2), writes
// data into it, and rewinds the descriptor to offset 0 so the returned fd is
// immediately ready to read.
//
// See https://pkg.go.dev/golang.org/x/sys@v0.46.0/unix#MemfdCreate
// and https://man7.org/linux/man-pages/man2/memfd_create.2.html
func writeMemfd(name string, data []byte) (int, error) {
	// MFD_CLOEXEC sets close-on-exec so the fd is not accidentally leaked
	// across an exec() unless the caller deliberately passes it along.
	fd, err := unix.MemfdCreate(name, unix.MFD_CLOEXEC)
	if err != nil {
		return -1, fmt.Errorf("binmem: memfd_create(%q): %w", name, err)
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
