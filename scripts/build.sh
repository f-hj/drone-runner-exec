#!/bin/sh

# disable cgo
export CGO_ENABLED=0

set -e
set -x

# stamp the version into the binary so that --version reports the release
# it was built from. drone sets DRONE_TAG on a tag build.
VERSION=${DRONE_TAG:-0.0.0}
VERSION=${VERSION#v}
LDFLAGS="-X github.com/drone-runners/drone-runner-exec/command.version=${VERSION}"

go build -ldflags "${LDFLAGS}" -o release/native/drone-runner-exec
