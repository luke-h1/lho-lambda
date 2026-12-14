#!/bin/bash

set -euo pipefail

step() {
  printf '\n\033[0;34m==> %s\033[0m\n' "$1"
}

step "gofmt"
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
  echo "$unformatted"
  exit 1
fi

step "go vet"
go vet ./...

step "go test -race"
go test -race ./...

step "Build Lambda binaries"
./scripts/build.sh

step "bun test"
bun test scripts

printf '\n\033[0;32mAll checks passed\033[0m\n'
