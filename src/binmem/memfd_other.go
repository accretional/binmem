//go:build !linux

package binmem

// writeMemfd is unsupported on non-Linux platforms because memfd_create(2) is a
// Linux-only syscall. The package still compiles everywhere (so callers can
// build cross-platform) but returns a clean runtime error here.
func writeMemfd(name string, data []byte) (int, error) {
	return -1, ErrUnsupportedPlatform
}
