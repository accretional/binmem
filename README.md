# binmem

Load data from a file or URI into an anonymous in-memory file descriptor
(a Linux **memfd**), so binary data can be passed to other processes or syscalls
without touching disk.

The Go package lives in [`src/binmem/`](src/binmem) — see its
[README](src/binmem/README.md) for the API and design.

## Quick start

```bash
./setup.sh        # idempotent env setup (run automatically by build.sh)
./build.sh        # compile + vet (Go 1.26)
./test.sh         # build + unit tests + testing/ integration scripts
./LET_IT_RIP.sh   # full local CI gate: build + test + fmt + race + coverage
```

binmem depends on `memfd_create(2)`, which is **Linux-only**. On a Linux host
with Go 1.26 the scripts run natively; on other hosts (e.g. macOS) they run
inside the `golang:1.26` Docker image automatically (see `scripts/with-go.sh`).

## Layout

```
src/binmem/       the binmem package (memfd.go, memfd_linux.go, memfd_other.go)
testing/          shell-driven integration tests (see testing/README.md)
docs/claude-notes/ working notes / progress logs
setup.sh build.sh test.sh LET_IT_RIP.sh   project scripts (see CLAUDE.md)
```

## License

[MIT](LICENSE).
