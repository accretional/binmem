// Package binmem creates in-memory file descriptors ("memfds") populated from
// local files or remote URIs, so binary data can be handed to other processes
// or syscalls without ever touching disk.
//
// The core mechanism is the Linux memfd_create(2) syscall, exposed by
// golang.org/x/sys/unix as MemfdCreate:
//
//   - https://pkg.go.dev/golang.org/x/sys@v0.46.0/unix#MemfdCreate
//   - https://man7.org/linux/man-pages/man2/memfd_create.2.html
//
// memfd_create is Linux-only. On every other platform the public functions
// compile but return ErrUnsupportedPlatform at runtime.
package binmem

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"runtime"
)

// ErrUnsupportedPlatform is returned by SetMemFd and LoadMemFd on platforms
// that do not implement memfd_create(2) (everything other than Linux).
var ErrUnsupportedPlatform = errors.New("binmem: memfd_create is only supported on Linux")

// goos records the runtime operating system (runtime.GOOS), captured once at
// package init so platform decisions live in a single place.
var goos string

func init() {
	goos = runtime.GOOS
}

// hasMemFdImpl reports whether the current platform has a working memfd
// implementation. Today that means Linux (memfd_create is Linux-only); when we
// add darwin (or other) workarounds, this is the single place to extend.
func hasMemFdImpl() bool {
	return goos == "linux"
}

// LoadMemFd reads the contents addressed by uri into memory and stores them in
// an anonymous in-memory file (a memfd), then returns the open file descriptor
// positioned at offset 0 and ready to read.
//
// uri may be:
//   - a bare filesystem path ("/tmp/x.bin" or "./x.bin")
//   - a file:// URL
//   - an http:// or https:// URL
//
// name is a debugging label for the memfd; it appears in /proc/<pid>/fd and
// need not be unique. The caller owns the returned descriptor and must close it
// (e.g. with unix.Close) when finished with it.
func LoadMemFd(uri string, name string) (int, error) {
	if !hasMemFdImpl() {
		return -1, ErrUnsupportedPlatform
	}
	data, err := readURI(uri)
	if err != nil {
		return -1, fmt.Errorf("binmem: load %q: %w", uri, err)
	}
	return SetMemFd(data, name)
}

// SetMemFd creates an anonymous in-memory file (a memfd), writes data into it,
// and returns the open file descriptor positioned at offset 0. It is called by
// LoadMemFd once the source bytes have been read, and may also be used directly.
//
// data may be []byte, string, or an io.Reader; any other type is an error.
// name is a debugging label (see LoadMemFd). The caller owns the returned
// descriptor and must close it when finished with it.
func SetMemFd(data any, name string) (int, error) {
	if !hasMemFdImpl() {
		return -1, ErrUnsupportedPlatform
	}
	b, err := toBytes(data)
	if err != nil {
		return -1, err
	}
	return writeMemfd(name, b)
}

// toBytes normalizes the supported input types into a byte slice.
func toBytes(data any) ([]byte, error) {
	switch v := data.(type) {
	case nil:
		return nil, errors.New("binmem: data is nil")
	case []byte:
		return v, nil
	case string:
		return []byte(v), nil
	case io.Reader:
		b, err := io.ReadAll(v)
		if err != nil {
			return nil, fmt.Errorf("binmem: read data: %w", err)
		}
		return b, nil
	default:
		return nil, fmt.Errorf("binmem: unsupported data type %T (want []byte, string, or io.Reader)", data)
	}
}

// readURI fetches the bytes addressed by uri. See LoadMemFd for accepted forms.
func readURI(uri string) ([]byte, error) {
	u, err := url.Parse(uri)
	if err != nil {
		// Not parseable as a URL; treat it as a bare filesystem path.
		return os.ReadFile(uri)
	}
	switch u.Scheme {
	case "", "file":
		path := uri
		if u.Scheme == "file" {
			path = u.Path
		}
		return os.ReadFile(path)
	case "http", "https":
		resp, err := http.Get(uri)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("unexpected HTTP status %s", resp.Status)
		}
		return io.ReadAll(resp.Body)
	default:
		return nil, fmt.Errorf("unsupported URI scheme %q", u.Scheme)
	}
}
