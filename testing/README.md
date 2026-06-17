# testing/

Integration / end-to-end test scripts for binmem, plus a reproducible
cross-platform test environment.

`test.sh` (at the repo root) runs, in order:

1. `build.sh` — compile + vet (`go build ./...`, `go vet ./...`).
2. **Go unit tests** — `go test ./...`, including the in-tree tests in
   [`src/binmem/`](../src/binmem) (e.g. `memfd_test.go`).
3. **Every shell script in this directory** — all `testing/*.sh` and
   `testing/*/*.sh`, in shell glob order.

> **Note:** the Go unit tests live next to the code under `src/` (Go convention:
> `*_test.go` files in the same package). This directory is for higher-level,
> shell-driven checks that exercise the built artifacts and the public API as an
> external consumer.

## Reproducible, cross-platform runs (Docker)

binmem relies on `memfd_create(2)`, which is **Linux-only**. To get an identical
environment on any host, [`Dockerfile`](Dockerfile) pins a Linux Go 1.26
toolchain and runs the project's own `test.sh`, with the repo **mounted** at
`/src` at run time (so it always tests your working tree — nothing is copied
into the image):

```bash
# one command:
scripts/docker-test.sh

# or by hand:
docker build -f testing/Dockerfile -t binmem-test .
docker run --rm -v "$PWD":/src binmem-test
```

Inside the container, `test.sh` detects the native Linux Go toolchain and runs
`go` directly — no nested Docker.

The convenience wrapper lives at [`../scripts/docker-test.sh`](../scripts/docker-test.sh),
**not** here, on purpose: `test.sh` runs every `testing/*.sh`, so a
Docker-launching script in this directory would try to nest Docker inside the
test container.

## Execution environment for scripts here

When `test.sh` runs the scripts in this directory, each one can assume:

- a Linux kernel (so `memfd_create` works),
- the `go` toolchain on `PATH`,
- the current working directory is the repo root.

## Adding a test

Drop a new `*.sh` file here (or in a subdirectory one level deep) that exits
non-zero on failure. It is picked up automatically — no registration needed.
Keep each script self-contained and idempotent, and do **not** launch Docker
from within it (see above).

Current contents:

- `smoke.sh` — runs `cmd/memfd-roundtrip`, an external program that loads a temp
  file into a memfd via `binmem.LoadMemFd` and verifies the bytes round-trip.
- `cmd/memfd-roundtrip/` — the small Go program `smoke.sh` builds and runs.
- `Dockerfile` — the reproducible test image described above.
