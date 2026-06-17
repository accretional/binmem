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

## Flags as typed enums + sealing (done)

- Added `MemfdFlags` (typed bitmask: `CloseOnExec`, `AllowSealing`, `HugeTLB`,
  `NoExecSeal`, `Exec`) with `1<<iota` values mirroring the kernel `MFD_*` bits,
  plus `Has`. Exported as the reusable template (see repo CLAUDE.md §4).
- **Drift guard**: `TestFlagValuesMatchKernel` asserts each const equals
  `unix.MFD_*`. Constant values were pulled from the pinned x/sys in the module
  cache, e.g.:
  `docker run --rm -v binmem-go-mod:/go/pkg/mod golang:1.26 bash -c 'grep -rhoE "MFD_[A-Z0-9_]+[[:space:]]*=[[:space:]]*0x[0-9a-fA-F]+" /go/pkg/mod/golang.org/x/sys@v0.46.0/unix/ | sort -u'`
  (confirmed: CLOEXEC=0x1, ALLOW_SEALING=0x2, HUGETLB=0x4, NOEXEC_SEAL=0x8,
  EXEC=0x10; HUGE_* are a `<<26` size sub-field, not flags; seals
  F_SEAL_SEAL/SHRINK/GROW/WRITE = 0x1/0x2/0x4/0x8).
- Flags are **internal-only** for now (not on public signatures). `SetMemFd`
  uses `defaultFlags = CloseOnExec`; `ImmutableMemFd` uses
  `CloseOnExec | AllowSealing`.
- **`ImmutableMemFd(data, name)`**: creates with `AllowSealing`, writes, then
  `fcntl(F_ADD_SEALS, F_SEAL_SEAL|SHRINK|GROW|WRITE)`. Tests
  (`memfd_linux_test.go`, `//go:build linux`) verify round-trip, that the seals
  are present, that writes are rejected afterward, and that `SetMemFd` is *not*
  write-sealed.
- **CloseOnExec default is temporary** — see the NOTE on `defaultFlags`: we
  explicitly want to pass/dedupe/share memory with child processes, which needs
  the fd to survive `execve`. Adding that means revisiting this default and
  giving the public API explicit flag handling.

## TODO / next steps

- [ ] Child sharing: revisit the `CloseOnExec` default and add explicit flag
      handling on the public API (so fds can be inherited across `execve` for
      passing/deduping/sharing memory with children).
- [ ] `MFD_HUGE_*` page-size sub-field as its own enum (paired with `HugeTLB`),
      if/when needed.
- [ ] Locking (requested earlier): coordinate concurrent access / racing
      writers. Sealing now covers the immutable case; mutable sharing may want
      an in-process mutex map or `F_SEAL_FUTURE_WRITE`.
- [ ] A way to keep track of the data (requested earlier): registry mapping
      name → fd (+ metadata: size, source URI, checksum?). Decide ownership /
      close semantics once tracked.
- [ ] Consider supported `data any` encodings (gob/json?) once tracking lands.
