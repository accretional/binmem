# Work log: binmem memfd loader

Initial implementation of the `binmem` package: load data from a file/URI into
a Linux memfd. See [CLAUDE.md](../../CLAUDE.md) for repo conventions.

## Reference docs used

- `MemfdCreate` — https://pkg.go.dev/golang.org/x/sys@v0.46.0/unix#MemfdCreate
  → `func MemfdCreate(name string, flags int) (fd int, err error)`
- `memfd_create(2)` — https://man7.org/linux/man-pages/man2/memfd_create.2.html

## Design decisions

- **`memfd_create` is Linux-only.** Split the code so the package compiles
  everywhere: portable logic in `memfd.go`; the syscall in `memfd_linux.go`
  (`//go:build linux`); a stub in `memfd_other.go` (`//go:build !linux`) that
  returns `ErrUnsupportedPlatform`.
- **`LoadMemFd` → `SetMemFd`.** `LoadMemFd` reads the URI (bare path, `file://`,
  or `http(s)://`) into bytes, then calls `SetMemFd`, which creates the memfd,
  writes the bytes, and rewinds to offset 0 so the returned fd is read-ready.
- **`SetMemFd(data any, ...)`** accepts `[]byte`, `string`, or `io.Reader`;
  other types error. (Room to grow when we add data tracking — see TODO.)
- **`MFD_CLOEXEC`** is set so the fd isn't leaked across exec unless intended.
- **Caller owns the fd.** We don't wrap it in `os.NewFile` internally (its
  finalizer would close the fd). Tests read via raw `unix.Read`.

## Build/test environment

- Dev host: macOS/arm64. Build + test run in Linux via the `golang:1.26` Docker
  image (native linux/arm64 under Colima — no emulation), orchestrated by
  `scripts/with-go.sh` and the project scripts.

## Bugs / environment issues found

- **Colima VM had no `/etc/resolv.conf`** → all Docker registry pulls failed
  with `lookup ... on [::1]:53: connection refused`. Fixed by restarting Colima
  with explicit DNS: `colima stop && colima start --dns 1.1.1.1 --dns 8.8.8.8`.
  (No containers/images were lost — the VM was empty.) If pulls start failing
  again with `[::1]:53`, re-check the VM resolver.

## Updates

- Added a runtime platform guard per request: `init()` captures `runtime.GOOS`
  into a package var `goos`; internal `hasMemFdImpl()` returns `goos == "linux"`;
  both `LoadMemFd` and `SetMemFd` return `ErrUnsupportedPlatform` when it's
  false. This is the single extension point for future darwin workarounds
  (alongside `memfd_other.go`).
- Reproducible cross-platform testing: `testing/Dockerfile` pins Linux Go 1.26
  and runs the project's own `test.sh` with the repo **mounted** at `/src` (not
  copied), driven by `scripts/docker-test.sh`. Inside the container the scripts
  detect the native Linux toolchain and run `go` directly (no nested Docker).
  (Dropped an earlier `testing/main.go` Go harness in favor of this.)

## TODO / next steps

- [ ] Locking (requested next): coordinate concurrent access to a memfd /
      prevent racing writers. Look at file seals (`fcntl(F_ADD_SEALS)` via
      `unix.FcntlInt` + `MFD_ALLOW_SEALING`) and/or an in-process mutex map.
- [ ] A way to keep track of the data (requested next): registry mapping
      name → fd (+ metadata: size, source URI, checksum?). Decide ownership /
      close semantics once tracked.
- [ ] Consider supported `data any` encodings (gob/json?) once tracking lands.
