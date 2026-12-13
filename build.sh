#!/bin/sh
# Build the router binaries into ./dist
#   xray-linux-*         VLESS over raw (tcp)
#   xray-xhttp-linux-*   VLESS over XHTTP
set -e
cd "$(dirname "$0")"
mkdir -p dist

build() { # GOARCH output [tag]
	echo "building $2"
	CGO_ENABLED=0 GOOS=linux GOARCH="$1" GOMIPS=softfloat \
		go build -o "dist/$2" -tags "$3" -trimpath -buildvcs=false \
		-ldflags "-X github.com/xtls/xray-core/core.build=mini-${3:-raw} -s -w -buildid=" ./main
}

build arm64 xray-linux-arm64
build mipsle xray-linux-mipsle-softfloat
build arm64 xray-xhttp-linux-arm64 xhttp
build mipsle xray-xhttp-linux-mipsle-softfloat xhttp
ls -l dist