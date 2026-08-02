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

# linux
GOOS=linux GOARCH=amd64 go build -ldflags "${LDFLAGS}" -o release/linux/amd64/drone-runner-exec
GOOS=linux GOARCH=arm64 go build -ldflags "${LDFLAGS}" -o release/linux/arm64/drone-runner-exec
GOOS=linux GOARCH=arm   go build -ldflags "${LDFLAGS}" -o release/linux/arm/drone-runner-exec
GOOS=linux GOARCH=386   go build -ldflags "${LDFLAGS}" -o release/linux/386/drone-runner-exec

# windows
GOOS=windows GOARCH=amd64 go build -ldflags "${LDFLAGS}" -o release/windows/amd64/drone-runner-exec.exe
GOOS=windows GOARCH=386   go build -ldflags "${LDFLAGS}" -o release/windows/386/drone-runner-exec.exe

# darwin
GOOS=darwin GOARCH=amd64 go build -ldflags "${LDFLAGS}" -o release/darwin/amd64/drone-runner-exec
GOOS=darwin GOARCH=arm64 go build -ldflags "${LDFLAGS}" -o release/darwin/arm64/drone-runner-exec

# freebsd
GOOS=freebsd GOARCH=amd64 go build -ldflags "${LDFLAGS}" -o release/freebsd/amd64/drone-runner-exec
GOOS=freebsd GOARCH=arm   go build -ldflags "${LDFLAGS}" -o release/freebsd/arm/drone-runner-exec
GOOS=freebsd GOARCH=386   go build -ldflags "${LDFLAGS}" -o release/freebsd/386/drone-runner-exec

# netbsd
GOOS=netbsd GOARCH=amd64 go build -ldflags "${LDFLAGS}" -o release/netbsd/amd64/drone-runner-exec
GOOS=netbsd GOARCH=arm   go build -ldflags "${LDFLAGS}" -o release/netbsd/arm/drone-runner-exec

# openbsd
GOOS=openbsd GOARCH=amd64 go build -ldflags "${LDFLAGS}" -o release/openbsd/amd64/drone-runner-exec
GOOS=openbsd GOARCH=arm   go build -ldflags "${LDFLAGS}" -o release/openbsd/arm/drone-runner-exec
GOOS=openbsd GOARCH=386   go build -ldflags "${LDFLAGS}" -o release/openbsd/386/drone-runner-exec

# dragonfly
GOOS=dragonfly GOARCH=amd64 go build -ldflags "${LDFLAGS}" -o release/dragonfly/amd64/drone-runner-exec

# solaris
GOOS=solaris GOARCH=amd64 go build -ldflags "${LDFLAGS}" -o release/solaris/amd64/drone-runner-exec
