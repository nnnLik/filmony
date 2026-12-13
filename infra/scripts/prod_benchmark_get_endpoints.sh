#!/usr/bin/env bash
# Prod GET benchmark (Go filmony-api). Same short-profile rules as legacy Python script.
set -euo pipefail

SSH_HOST="${SSH_HOST:-homelab}"
CONTAINER="${BENCHMARK_CONTAINER:-filmony-backend}"
PROFILE_SLUG="${BENCHMARK_PROFILE_SLUG:-u83128ffb7116}"
BENCH_PROFILE="${BENCHMARK_PROFILE:-short}"
OUT_PATH="${BENCHMARK_OUT:-/tmp/get-benchmark-${PROFILE_SLUG}-${BENCH_PROFILE}.json}"
BASE_URL="${BENCHMARK_BASE_URL:-}"
LEGACY_ASGI_SKIPS="${BENCHMARK_LEGACY_ASGI_SKIPS:-0}"

ARGS=(
  benchmark get-endpoints
  --user-profile-slug "$PROFILE_SLUG"
  --benchmark-profile "$BENCH_PROFILE"
  --out "$OUT_PATH"
)
if [[ -n "$BASE_URL" ]]; then
  ARGS+=(--base-url "$BASE_URL")
fi
if [[ "$LEGACY_ASGI_SKIPS" == "1" ]]; then
  ARGS+=(--legacy-asgi-skips)
fi

exec ssh -o ConnectTimeout=30 "$SSH_HOST" \
  docker exec -i "$CONTAINER" filmony-cli "${ARGS[@]}"