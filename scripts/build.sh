#!/bin/bash

set -euo pipefail

build() {
  local command="$1" package="$2"
  rm -rf ".build/release/${package}"
  mkdir -p ".build/release/${package}"
  GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build \
    -tags lambda.norpc \
    -trimpath \
    -ldflags="-s -w" \
    -o ".build/release/${package}/bootstrap" \
    "./cmd/${command}"
}

build api lambda-package
build authorizer authorizer-package
build alarm-notifier alarm-notifier-package
