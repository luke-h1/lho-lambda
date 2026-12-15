#!/bin/bash

set -euo pipefail

current="$(bun -e 'console.log(require("./package.json").version)')"
git fetch -q --tags origin

if ! git rev-parse -q --verify "refs/tags/v${current}" >/dev/null &&
  bun scripts/release-notes.ts show --version "${current}" >/dev/null 2>&1; then
  echo "${current}"
else
  bun scripts/release-notes.ts next
fi
