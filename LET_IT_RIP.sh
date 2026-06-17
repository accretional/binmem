#!/usr/bin/env bash
# LET_IT_RIP.sh — full local CI gate. Run this before pushing.
#
# It does build + test (via test.sh, which itself calls build.sh -> setup.sh)
# and then "some other stuff": gofmt verification, race-enabled tests, and a
# coverage summary. Add any further whole-project validation here so it runs for
# everyone (see CLAUDE.md).
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$REPO_ROOT"

echo "############################################"
echo "#            binmem :: LET IT RIP          #"
echo "############################################"

# build + unit tests + integration scripts
"${REPO_ROOT}/test.sh"

echo "==> gofmt check (src/)"
unformatted="$("${REPO_ROOT}/scripts/with-go.sh" gofmt -l src/ 2>/dev/null || true)"
if [ -n "${unformatted}" ]; then
  echo "ERROR: these files are not gofmt-clean:" >&2
  echo "${unformatted}" >&2
  exit 1
fi
echo "  gofmt clean"

echo "==> race-enabled tests: go test -race ./..."
"${REPO_ROOT}/scripts/with-go.sh" go test -race ./...

echo "==> coverage summary"
"${REPO_ROOT}/scripts/with-go.sh" bash -c 'go test -cover ./... | sed "s/^/  /"'

echo
echo "LET_IT_RIP complete -- build green, tests green, ready to push."
