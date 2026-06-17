#!/usr/bin/env bash
# docker-test.sh — reproducible, cross-platform test run.
#
# Builds the testing image (testing/Dockerfile) and runs the project's test.sh
# inside it with the working tree mounted at /src. Works on any host with
# Docker; on a Linux host with Go 1.26 you can also just run ./test.sh directly.
#
# This lives in scripts/ (not testing/) on purpose: test.sh executes every
# testing/*.sh, and a Docker-launching script there would try to nest Docker
# inside the test container.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

IMAGE="${BINMEM_TEST_IMAGE:-binmem-test}"

echo "==> building test image ${IMAGE} (testing/Dockerfile)"
docker build -f testing/Dockerfile -t "${IMAGE}" .

# Persist module + build caches across runs (idempotent).
docker volume create binmem-go-mod   >/dev/null
docker volume create binmem-go-build >/dev/null

echo "==> running ./test.sh in ${IMAGE} with the repo mounted at /src"
exec docker run --rm \
  -v "${REPO_ROOT}:/src" \
  -v binmem-go-mod:/go/pkg/mod \
  -v binmem-go-build:/root/.cache/go-build \
  "${IMAGE}"
