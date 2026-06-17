# CLAUDE.md — working conventions for this repo (binmem)

Instructions for any Claude (or human) working in this repository. Read this
first, and keep it current.

## What this repo is

`binmem` loads data from files/URIs into anonymous in-memory file descriptors
(Linux **memfds**). The package lives in [`src/binmem/`](src/binmem). The core
syscall is `memfd_create(2)`, which is **Linux-only**, so all build/test runs
happen in a Linux Go 1.26 environment (native on Linux, otherwise the
`golang:1.26` Docker image via `scripts/with-go.sh`).

## Conventions (follow these)

### 1. Always use the project scripts; put validation in them

Develop and validate through the project-level scripts so the same checks run
for everyone, everywhere — never hand-run ad hoc `go build`/`go test` as the
source of truth:

- **`setup.sh`** — idempotent environment setup (toolchain/image/caches, deps).
  Safe to run repeatedly; `build.sh` runs it on every build.
- **`build.sh`** — runs `setup.sh`, then compiles + vets (Go 1.26).
- **`test.sh`** — runs `build.sh`, then all Go unit tests, then every
  `testing/*.sh` and `testing/*/*.sh` integration script.
- **`LET_IT_RIP.sh`** — runs build + test, then the extra gates (gofmt, race
  tests, coverage). Run this before pushing.

When you add useful tests, checks, or validation, **wire them into these
scripts** (or add a `testing/*.sh` script) so they run for others — don't leave
them as one-off commands in your shell.

### 2. Reference linked docs as you work, and record the links

When working against an external API/syscall, **consult the authoritative docs
and link them** in the nearest `README.md`, then actually reference them while
coding (signatures, flags, semantics). Make this a habit throughout the repo.

Key references for the current code:
- `golang.org/x/sys/unix.MemfdCreate` —
  https://pkg.go.dev/golang.org/x/sys@v0.46.0/unix#MemfdCreate
- `memfd_create(2)` — https://man7.org/linux/man-pages/man2/memfd_create.2.html

(see also [`src/binmem/README.md`](src/binmem/README.md)).

### 3. Keep a working log

As you work, log progress, decisions, TODOs, and any bugs found (including in
related repos/tools) in `docs/claude-notes/<work-name-of-your-choice>.md`. Start
a new file per unit of work; link related notes. This is a durable trail for the
next session — not a substitute for code comments.

### 4. Model low-level flags as typed bitmask enums (with a drift guard)

For the kernel/syscall flag sets these low-level interfaces expose (combined
with bitwise OR), use the canonical Go pattern, established by `MemfdFlags` in
`src/binmem/memfd.go`:

- a named integer type per flag domain (not a shared/global flag int);
- `1 << iota` constants whose values mirror the kernel bits;
- a `Has` helper (and `String()` where useful);
- a **drift-guard test** asserting the constants still equal the underlying
  `x/sys/unix` values (e.g. `TestFlagValuesMatchKernel`), so a kernel/x-sys
  renumber fails loudly instead of corrupting a syscall;
- where a "flag" is actually a sub-field (e.g. `MFD_HUGE_*` page sizes), model
  it as a separate enum, not an OR-able bit.

Pull the authoritative constant values from the pinned `x/sys` in the module
cache (see the grep used in the work log) rather than from memory.

## Layout

```
src/binmem/        package code: memfd.go (portable), memfd_linux.go (syscall),
                   memfd_other.go (non-Linux stub), memfd_test.go
testing/           shell integration tests + testing/cmd/ helper programs
docs/claude-notes/ working notes / progress logs
scripts/with-go.sh native-or-Docker Linux Go 1.26 runner
setup.sh build.sh test.sh LET_IT_RIP.sh
```

## Gotchas

- The dev host is macOS/arm64; `memfd_create` is Linux-only, so the package's
  real path only runs on Linux. The non-Linux build returns
  `ErrUnsupportedPlatform`. Scripts transparently use Docker on macOS.
- Don't wrap a memfd fd you intend to keep in `os.NewFile` and let it go out of
  scope — its finalizer will close the fd. Use raw `unix.Read`/`unix.Write`, or
  keep the `*os.File` alive and close it yourself.
