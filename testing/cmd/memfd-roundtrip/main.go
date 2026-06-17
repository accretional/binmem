// Command memfd-roundtrip is a small end-to-end check of the binmem public API,
// driven by testing/smoke.sh. It writes random bytes to a temp file, loads them
// into a memfd via binmem.LoadMemFd, reads the fd back, and verifies a match.
//
// It exercises binmem as an external consumer of the package (a different Go
// package than the in-tree unit tests in src/binmem).
package main

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"

	"github.com/accretional/binmem/src/binmem"
	"golang.org/x/sys/unix"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "FAIL:", err)
		os.Exit(1)
	}
	fmt.Println("OK: memfd round-trip succeeded")
}

func run() error {
	dir, err := os.MkdirTemp("", "binmem-smoke-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	want := make([]byte, 256)
	if _, err := rand.Read(want); err != nil {
		return err
	}
	path := filepath.Join(dir, "input.bin")
	if err := os.WriteFile(path, want, 0o644); err != nil {
		return err
	}

	fd, err := binmem.LoadMemFd(path, "smoke")
	if err != nil {
		return err
	}
	defer unix.Close(fd)

	got := make([]byte, 0, len(want))
	buf := make([]byte, 64)
	for {
		n, rerr := unix.Read(fd, buf)
		if n > 0 {
			got = append(got, buf[:n]...)
		}
		if rerr != nil {
			return rerr
		}
		if n == 0 { // EOF
			break
		}
	}

	if len(got) != len(want) {
		return fmt.Errorf("length mismatch: want %d, got %d", len(want), len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			return fmt.Errorf("byte %d differs: want %#x, got %#x", i, want[i], got[i])
		}
	}
	return nil
}
