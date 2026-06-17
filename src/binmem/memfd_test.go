package binmem

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/sys/unix"
)

// newUUIDv4 returns a random RFC-4122 version-4 UUID string, generated from
// crypto/rand so each run has fresh, unique content (no external uuid
// dependency required).
func newUUIDv4(t *testing.T) string {
	t.Helper()
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatalf("rand.Read: %v", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10xx
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// readFD reads a descriptor to EOF using raw unix.Read so we never wrap it in
// an *os.File (whose finalizer would close the fd out from under the caller).
func readFD(fd int) ([]byte, error) {
	var out []byte
	buf := make([]byte, 4096)
	for {
		n, err := unix.Read(fd, buf)
		if n > 0 {
			out = append(out, buf[:n]...)
		}
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			return out, err
		}
		if n == 0 { // EOF
			return out, nil
		}
	}
}

// TestLoadMemFdRoundTrip writes a random UUID to /tmp/memfdtest/input.txt,
// loads it into a memfd via LoadMemFd, reads the fd back, and verifies the
// bytes match the original file contents.
func TestLoadMemFdRoundTrip(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skipf("memfd_create is Linux-only; skipping on %s", runtime.GOOS)
	}

	dir := "/tmp/memfdtest"
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	path := filepath.Join(dir, "input.txt")

	want := newUUIDv4(t)
	if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	t.Cleanup(func() { _ = os.Remove(path) })

	fd, err := LoadMemFd(path, "memfdtest-input")
	if err != nil {
		t.Fatalf("LoadMemFd(%q): %v", path, err)
	}
	defer unix.Close(fd)

	got, err := readFD(fd)
	if err != nil {
		t.Fatalf("read memfd: %v", err)
	}
	if string(got) != want {
		t.Fatalf("round-trip mismatch:\n  want %q\n  got  %q", want, string(got))
	}
}

// TestSetMemFdTypes exercises the accepted input types and the error path for
// an unsupported type.
func TestSetMemFdTypes(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skipf("memfd_create is Linux-only; skipping on %s", runtime.GOOS)
	}

	payload := []byte(newUUIDv4(t))

	cases := []struct {
		name string
		data any
	}{
		{"bytes", payload},
		{"string", string(payload)},
		{"reader", bytes.NewReader(payload)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fd, err := SetMemFd(tc.data, "memfdtest-"+tc.name)
			if err != nil {
				t.Fatalf("SetMemFd(%s): %v", tc.name, err)
			}
			defer unix.Close(fd)

			got, err := readFD(fd)
			if err != nil {
				t.Fatalf("read memfd: %v", err)
			}
			if !bytes.Equal(got, payload) {
				t.Fatalf("%s mismatch:\n  want %q\n  got  %q", tc.name, payload, got)
			}
		})
	}

	t.Run("unsupported", func(t *testing.T) {
		if _, err := SetMemFd(42, "memfdtest-int"); err == nil {
			t.Fatal("expected error for unsupported type, got nil")
		}
	})
}
