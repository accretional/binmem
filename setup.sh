#!/usr/bin/env bash
# setup.sh — prepare the build/test environment. Idempotent: build.sh runs this
# on every build, so it must be safe to run repeatedly. See CLAUDE.md for the
# project's script conventions.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$REPO_ROOT"

GO_IMAGE="${BINMEM_GO_IMAGE:-golang:1.26}"

native_go_ok() {
  [ "$(uname -s)" = "Linux" ] && command -v go >/dev/null 2>&1 || return 1
  [[ "$(go env GOVERSION 2>/dev/null)" == go1.26* ]]
}

echo "==> binmem setup (idempotent)"

if native_go_ok; then
  echo "  native Linux Go toolchain detected: $(go env GOVERSION)"
else
  if ! command -v docker >/dev/null 2>&1; then
    echo "  ERROR: this host is not Linux+Go1.26 and Docker is not installed." >&2
    echo "         binmem needs Linux (memfd_create is Linux-only). Install" >&2
    echo "         Docker, or run on Linux with Go 1.26, then re-run." >&2
    exit 1
  fi
  echo "  no native Linux Go 1.26; using Docker image ${GO_IMAGE}"
  if docker image inspect "${GO_IMAGE}" >/dev/null 2>&1; then
    echo "  image ${GO_IMAGE} already present"
  else
    echo "  pulling ${GO_IMAGE} ..."
    docker pull "${GO_IMAGE}"
  fi
  docker volume create binmem-go-mod   >/dev/null
  docker volume create binmem-go-build >/dev/null
fi

# Download module dependencies (idempotent; populates the module cache).
echo "  downloading module dependencies (go mod download)"
"${REPO_ROOT}/scripts/with-go.sh" go mod download

echo "==> setup complete"
