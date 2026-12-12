#!/usr/bin/env bash
set -euo pipefail
bash "$(dirname "$0")/backend-go-format.sh"
source "$(dirname "$0")/backend-go-common.sh"
run_backend_go_tool 'go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run --fix ./...'
