#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
exec docker compose -f "$ROOT/docker-compose.yml" exec -T -w /opt/filmony backend filmony-cli "$@"
