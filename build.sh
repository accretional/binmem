#!/usr/bin/env bash
# build.sh — compile and vet binmem with Go 1.26. Runs setup.sh first (which is
# idempotent), then builds in a Linux Go environment (native on Linux, otherwise
# the golang:1.26 Docker image). See CLAUDE.md for conventions.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$REPO_ROOT"

"${REPO_ROOT}/setup.sh"

echo "==> build: go build ./..."
"${REPO_ROOT}/scripts/with-go.sh" go build ./...

echo "==> build: go vet ./..."
"${REPO_ROOT}/scripts/with-go.sh" go vet ./...

echo "==> build OK"
