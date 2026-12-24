#!/bin/bash

set -eu

PACKAGE="${1:-lambda-package}"
PORT="${PORT:-9000}"
TASK_DIR=".build/release/$PACKAGE"

if [ -z "${SKIP_BUILD:-}" ]; then
  ./scripts/build.sh
fi

if [ ! -f "$TASK_DIR/bootstrap" ]; then
  echo "Missing $TASK_DIR/bootstrap" >&2
  exit 1
fi

echo "Serving $PACKAGE on http://localhost:$PORT/2015-03-31/functions/function/invocations"

exec docker run --rm \
  --platform linux/arm64 \
  -p "$PORT:8080" \
  -v "$PWD/$TASK_DIR:/var/task:ro" \
  -e LASTFM_API_KEY \
  -e LASTFM_USERNAME \
  -e API_KEY \
  -e SPOTIFY_CLIENT_ID \
  -e SPOTIFY_CLIENT_SECRET \
  -e SPOTIFY_REFRESH_TOKEN \
  -e DISCORD_WEBHOOK_URL \
  -e SENTRY_DSN \
  -e ENVIRONMENT=local \
  public.ecr.aws/lambda/provided:al2023 \
  bootstrap
