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

curl -sS "http://localhost:$PORT/2015-03-31/functions/function/invocations" \
  -H "Content-Type: application/json" \
  -d @- <<JSON
{
  "version": "2.0",
  "routeKey": "$METHOD $RAW_PATH",
  "rawPath": "$RAW_PATH",
  "rawQueryString": "$QUERY",
  "headers": { "x-consumer": "lhowsam-local" },
  "isBase64Encoded": false,
  "requestContext": {
    "accountId": "123456789012",
    "apiId": "local",
    "domainName": "localhost",
    "http": {
      "method": "$METHOD",
      "path": "$RAW_PATH",
      "protocol": "HTTP/1.1",
      "sourceIp": "127.0.0.1",
      "userAgent": "curl/local"
    },
    "requestId": "local-request-id",
    "routeKey": "$METHOD $RAW_PATH",
    "stage": "\$default",
    "timeEpoch": $(date +%s)000
  }
}
JSON
echo
