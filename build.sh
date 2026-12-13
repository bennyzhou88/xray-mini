#!/bin/sh
# Build the router binaries into ./dist
set -e
cd "$(dirname "$0")"
mkdir -p dist

build() { # GOARCH output
	echo "building $2"
	CGO_ENABLED=0 GOOS=linux GOARCH="$1" GOMIPS=softfloat \
		go build -o "dist/$2" -trimpath -buildvcs=false \
		-ldflags "-X github.com/xtls/xray-core/core.build=mini -s -w -buildid=" ./main
}

build arm64 xray-linux-arm64
build mipsle xray-linux-mipsle-softfloat
ls -l dist
