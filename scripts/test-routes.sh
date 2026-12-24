#!/bin/bash

# Usage: ./scripts/test-routes.sh [path] [method]
# Example: ./scripts/test-routes.sh /api/health GET
# Example: ./scripts/test-routes.sh '/api/now-playing?provider=spotify'

ROUTE_PATH="${1:-/}"
METHOD="${2:-GET}"
PATH_TO_TEST="${ROUTE_PATH%%\?*}"
QUERY=""
if [ "$PATH_TO_TEST" != "$ROUTE_PATH" ]; then
  QUERY="${ROUTE_PATH#*\?}"
fi

echo "Testing $METHOD $ROUTE_PATH"
echo ""

curl -X POST http://localhost:7000/invoke \
  -H "Content-Type: application/json" \
  -d "{
    \"version\": \"2.0\",
    \"routeKey\": \"$METHOD $PATH_TO_TEST\",
    \"rawPath\": \"$PATH_TO_TEST\",
    \"rawQueryString\": \"$QUERY\",
    \"headers\": {},
    \"isBase64Encoded\": false,
    \"requestContext\": {
      \"accountId\": \"123456789012\",
      \"apiId\": \"test-api-id\",
      \"domainName\": \"localhost\",
      \"domainPrefix\": \"test\",
      \"http\": {
        \"method\": \"$METHOD\",
        \"path\": \"$PATH_TO_TEST\",
        \"protocol\": \"HTTP/1.1\",
        \"sourceIp\": \"127.0.0.1\",
        \"userAgent\": \"curl/test\"
      },
      \"requestId\": \"test-request-id\",
      \"routeKey\": \"$METHOD $PATH_TO_TEST\",
      \"stage\": \"\$default\",
      \"time\": \"09/Dec/2024:00:00:00 +0000\",
      \"timeEpoch\": 1702080000000
    }
  }"

echo ""
echo ""
