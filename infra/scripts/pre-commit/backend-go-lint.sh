#!/usr/bin/env bash
set -euo pipefail
# shellcheck disable=SC1091
source "$(dirname "$0")/common.sh"
precommit_run_backend_go 'go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run ./...'
