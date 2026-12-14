#!/bin/bash

set -eu

ROUTE_PATH="${1:-/api/now-playing}"
METHOD="${2:-GET}"
PORT="${PORT:-9000}"
RAW_PATH="${ROUTE_PATH%%\?*}"
QUERY=""
if [ "$RAW_PATH" != "$ROUTE_PATH" ]; then
  QUERY="${ROUTE_PATH#*\?}"
fi

jq -n \
  --arg method "$METHOD" \
  --arg path "$RAW_PATH" \
  --arg query "$QUERY" \
  --arg apiKey "${API_KEY:-}" \
  --argjson time "$(date +%s)000" \
  '{
    version: "2.0",
    routeKey: "\($method) \($path)",
    rawPath: $path,
    rawQueryString: $query,
    headers: ({"x-consumer": "lhowsam-local"} + (if $apiKey == "" then {} else {"x-api-key": $apiKey} end)),
    isBase64Encoded: false,
    requestContext: {
      accountId: "123456789012",
      apiId: "local",
      domainName: "localhost",
      http: {method: $method, path: $path, protocol: "HTTP/1.1", sourceIp: "127.0.0.1", userAgent: "curl/local"},
      requestId: "local-request-id",
      routeKey: "\($method) \($path)",
      stage: "$default",
      timeEpoch: $time
    }
  }' |
  curl -sS "http://localhost:$PORT/2015-03-31/functions/function/invocations" \
    -H "Content-Type: application/json" \
    -d @-
echo
