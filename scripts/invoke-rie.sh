#!/bin/bash

set -euo pipefail

ROUTE_PATH="${1:-/api/now-playing}"
METHOD="${2:-GET}"
PORT="${PORT:-9000}"
RAW_PATH="${ROUTE_PATH%%\?*}"
QUERY=""
if [ "$RAW_PATH" != "$ROUTE_PATH" ]; then
  QUERY="${ROUTE_PATH#*\?}"
fi

METHOD="$METHOD" RAW_PATH="$RAW_PATH" QUERY="$QUERY" bun -e '
const { METHOD: method, RAW_PATH: path, QUERY: query, API_KEY: apiKey } = process.env;
const headers = { "x-consumer": "lhowsam-local", ...(apiKey ? { "x-api-key": apiKey } : {}) };
console.log(JSON.stringify({
  version: "2.0",
  routeKey: `${method} ${path}`,
  rawPath: path,
  rawQueryString: query,
  headers,
  isBase64Encoded: false,
  requestContext: {
    accountId: "123456789012",
    apiId: "local",
    domainName: "localhost",
    http: { method, path, protocol: "HTTP/1.1", sourceIp: "127.0.0.1", userAgent: "curl/local" },
    requestId: "local-request-id",
    routeKey: `${method} ${path}`,
    stage: "$default",
    timeEpoch: Date.now(),
  },
}));
' |
  curl -sS "http://localhost:$PORT/2015-03-31/functions/function/invocations" \
    -H "Content-Type: application/json" \
    -d @-
echo
