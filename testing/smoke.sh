#!/usr/bin/env bash
# smoke.sh — end-to-end check of the binmem public API via the external command
# testing/cmd/memfd-roundtrip. Invoked by test.sh inside the Linux Go
# environment (so `go` and a Linux kernel with memfd_create are available).
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.." # repo root

echo "[smoke] building + running memfd-roundtrip"
out="$(go run ./testing/cmd/memfd-roundtrip)"
echo "[smoke] ${out}"
case "${out}" in
  OK:*) echo "[smoke] PASS" ;;
  *)
    echo "[smoke] FAIL: unexpected output" >&2
    exit 1
    ;;
esac
