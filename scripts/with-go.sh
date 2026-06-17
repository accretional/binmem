#!/usr/bin/env bash
# with-go.sh — run a command in a Linux + Go 1.26 environment.
#
# binmem depends on memfd_create(2), a Linux-only syscall, so builds and tests
# must run on Linux. On a Linux host that already has Go 1.26 we run the command
# directly; everywhere else (e.g. macOS dev machines) we run it inside the
# golang:1.26 Docker image, which on Apple Silicon runs as native linux/arm64
# (no emulation).
#
# Usage: scripts/with-go.sh <command> [args...]
#   e.g. scripts/with-go.sh go build ./...
#        scripts/with-go.sh bash -c 'go test ./... && echo ok'
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GO_IMAGE="${BINMEM_GO_IMAGE:-golang:1.26}"

native_go_ok() {
  [ "$(uname -s)" = "Linux" ] && command -v go >/dev/null 2>&1 || return 1
  [[ "$(go env GOVERSION 2>/dev/null)" == go1.26* ]]
}

if [ "$#" -eq 0 ]; then
  echo "with-go.sh: no command given" >&2
  exit 2
fi

if native_go_ok; then
  exec "$@"
fi

if ! command -v docker >/dev/null 2>&1; then
  echo "with-go.sh: need either native Go 1.26 on Linux or Docker; found neither" >&2
  exit 1
fi

# Persist module + build caches across runs for speed. Created on demand by
# setup.sh; create here too so the script is usable standalone (idempotent).
docker volume create binmem-go-mod   >/dev/null
docker volume create binmem-go-build >/dev/null

exec docker run --rm \
  -v "${REPO_ROOT}:/src" \
  -v binmem-go-mod:/go/pkg/mod \
  -v binmem-go-build:/root/.cache/go-build \
  -w /src \
  -e GOFLAGS=-buildvcs=false \
  -e GOTOOLCHAIN=local \
  "${GO_IMAGE}" \
  "$@"
