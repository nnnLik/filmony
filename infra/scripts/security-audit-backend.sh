#!/usr/bin/env bash
# Audit backend-go module with govulncheck (stdlib + module deps). Fails on reachable findings.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT/apps/backend-go"

GO="${GOTOOLCHAIN:-go1.26.12}"
if ! command -v govulncheck >/dev/null 2>&1; then
  echo 'security-audit-backend: installing govulncheck…' >&2
  GOTOOLCHAIN="$GO" go install golang.org/x/vuln/cmd/govulncheck@latest
fi

GVC="$(go env GOPATH)/bin/govulncheck"
if [[ ! -x "$GVC" ]]; then
  echo "security-audit-backend: govulncheck not found at $GVC" >&2
  exit 1
fi

export GOTOOLCHAIN="$GO"
echo "security-audit-backend: GOTOOLCHAIN=$GO" >&2
"$GVC" ./...