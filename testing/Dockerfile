# Reproducible, cross-platform test environment for binmem.
#
# binmem depends on memfd_create(2) (Linux-only). This image pins a Linux Go
# 1.26 toolchain so anyone, on any host with Docker, can run the project's own
# test.sh in an identical environment. The repo is MOUNTED at /src at run time
# (not copied in), so it always tests your current working tree:
#
#   docker build -f testing/Dockerfile -t binmem-test .
#   docker run --rm -v "$PWD":/src binmem-test
#
# Or use the convenience wrapper, which also mounts the module/build caches:
#   scripts/docker-test.sh
#
# Inside this container, test.sh -> setup.sh / scripts/with-go.sh detect the
# native Linux Go 1.26 toolchain and run `go` directly (no nested Docker).
FROM golang:1.26

WORKDIR /src

# -buildvcs=false: .git is mounted but we don't need VCS stamping (also avoids
#   git "dubious ownership" errors on the mounted tree).
# GOTOOLCHAIN=local: always use this image's Go; never auto-download another.
ENV GOFLAGS=-buildvcs=false \
    GOTOOLCHAIN=local

# Run the project's own test suite. Expects the repo mounted at /src.
CMD ["bash", "./test.sh"]
