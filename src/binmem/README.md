# binmem

`binmem` loads data — from a local file or a remote URI — into an anonymous,
in-memory file descriptor (a **memfd**) so binary data can be handed to other
processes or syscalls without ever touching disk.

Import path: `github.com/accretional/binmem/src/binmem`

## How it works

The package is a thin, ergonomic wrapper over the Linux `memfd_create(2)`
syscall, exposed by `golang.org/x/sys/unix` as `MemfdCreate`. A memfd is a
file that lives only in anonymous memory; it has no name on any filesystem but
behaves like a regular file (you can `read`, `write`, `seek`, `mmap`, and pass
the fd to other processes).

### Reference docs (read these when working on this package)

- `MemfdCreate` — https://pkg.go.dev/golang.org/x/sys@v0.46.0/unix#MemfdCreate
  (signature: `func MemfdCreate(name string, flags int) (fd int, err error)`)
- `memfd_create(2)` man page — https://man7.org/linux/man-pages/man2/memfd_create.2.html

> Per the repo conventions in [`../../CLAUDE.md`](../../CLAUDE.md): when working
> on this package, consult the links above and keep them current here.

## API

```go
func LoadMemFd(uri string, name string) (int, error)
func SetMemFd(data any, name string) (int, error)
func ImmutableMemFd(data any, name string) (int, error)
```

### `LoadMemFd(uri, name)`

Reads the bytes addressed by `uri` and stores them in a new memfd, returning the
open file descriptor positioned at offset `0` (ready to read). `uri` may be:

- a bare filesystem path — `"/tmp/x.bin"`, `"./x.bin"`
- a `file://` URL
- an `http://` / `https://` URL

It reads the source into memory and then calls `SetMemFd`.

### `SetMemFd(data, name)`

Creates a memfd, writes `data` into it, rewinds to offset `0`, and returns the
fd. `data` may be `[]byte`, `string`, or an `io.Reader`; any other type returns
an error.

In all of these `name` is only a debugging label (it shows up in
`/proc/<pid>/fd/`) and need not be unique. **The caller owns the returned
descriptor** and must close it (e.g. `unix.Close(fd)`) when done.

### `ImmutableMemFd(data, name)`

Like `SetMemFd`, but after writing it **seals** the memfd so its contents can
never change, grow, or shrink, and no further seals can be added
(`F_SEAL_WRITE | F_SEAL_GROW | F_SEAL_SHRINK | F_SEAL_SEAL` via
`fcntl(F_ADD_SEALS)`). The returned fd stays readable but is no longer writable.
Sealing requires `MFD_ALLOW_SEALING` at creation, which this path enables by
default. See [File seals](https://man7.org/linux/man-pages/man2/fcntl.2.html).

## Flags

`MemfdFlags` is a typed bitmask of `memfd_create(2)` flags, combined with `|`
and tested with `Has`. The constants mirror the kernel `MFD_*` bits:

| Constant | Kernel bit | Meaning |
|---|---|---|
| `CloseOnExec` | `MFD_CLOEXEC` (0x1) | close the fd on `execve` |
| `AllowSealing` | `MFD_ALLOW_SEALING` (0x2) | permit `fcntl` seals |
| `HugeTLB` | `MFD_HUGETLB` (0x4) | back with huge pages (excl. with `AllowSealing`) |
| `NoExecSeal` | `MFD_NOEXEC_SEAL` (0x8) | non-executable, sealed against `+x` |
| `Exec` | `MFD_EXEC` (0x10) | executable |

```go
f := binmem.CloseOnExec | binmem.AllowSealing
f.Has(binmem.AllowSealing) // true
```

> The flags are **not** wired into the public function signatures yet — they're
> used only internally (`SetMemFd` defaults to `CloseOnExec`; `ImmutableMemFd`
> adds `AllowSealing`). `CloseOnExec` is a temporary default: a goal of binmem is
> to pass/share memory with child processes, which needs the fd to survive
> `execve`, so the default and the API will gain explicit flag handling later
> (see [`../../docs/claude-notes/binmem-memfd.md`](../../docs/claude-notes/binmem-memfd.md)).
> A `TestFlagValuesMatchKernel` drift guard asserts the constants still equal the
> kernel `MFD_*` values — the template pattern for the repo's other low-level
> interfaces.

## Platform support

`memfd_create` is **Linux-only**. The package compiles on all platforms so
cross-platform builds don't break, but on non-Linux systems `LoadMemFd` and
`SetMemFd` return `ErrUnsupportedPlatform`. Build and test therefore run in a
Linux Go environment — see the repo-root `build.sh` / `test.sh` and
`scripts/with-go.sh`.

## Example

```go
fd, err := binmem.LoadMemFd("/tmp/payload.bin", "payload")
if err != nil {
    log.Fatal(err)
}
defer unix.Close(fd)
// fd is a normal Linux fd positioned at offset 0; read it, mmap it, or pass it
// to another process (e.g. via fork/exec or SCM_RIGHTS).
```

## Tests

- Unit tests: `src/binmem/memfd_test.go` (round-trips a random UUID through
  `/tmp/memfdtest/input.txt`).
- Integration: `testing/smoke.sh` → `testing/cmd/memfd-roundtrip`.

Run everything with `./test.sh` (or `./LET_IT_RIP.sh`) from the repo root.
