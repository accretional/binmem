//go:build !linux

package binmem

// memfd_create(2) and file seals are Linux-only; these stubs keep the package
// compiling on other platforms and return a clean runtime error. hasMemFdImpl
// (in memfd.go) gates the public API before these are ever reached.

func writeMemfd(name string, data []byte, flags MemfdFlags) (int, error) {
	return -1, ErrUnsupportedPlatform
}

func writeSealedMemfd(name string, data []byte, flags MemfdFlags) (int, error) {
	return -1, ErrUnsupportedPlatform
}
