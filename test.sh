#!/usr/bin/env bash
# test.sh — build, then run all Go unit tests, then every integration script
# under testing/ (testing/*.sh and testing/*/*.sh). See testing/README.md.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$REPO_ROOT"

"${REPO_ROOT}/build.sh"

echo "==> unit tests: go test ./..."
"${REPO_ROOT}/scripts/with-go.sh" go test ./...

echo "==> integration scripts under testing/"
# Run testing/*.sh and testing/*/*.sh inside the same Linux Go environment as
# the unit tests, so they have `go` and a Linux kernel (memfd_create) available.
"${REPO_ROOT}/scripts/with-go.sh" bash -c '
  set -euo pipefail
  shopt -s nullglob
  ran=0
  for f in testing/*.sh testing/*/*.sh; do
    echo "---- RUN ${f}"
    bash "${f}"
    ran=$((ran + 1))
  done
  echo "---- ran ${ran} integration script(s)"
'

echo "==> all tests passed"
