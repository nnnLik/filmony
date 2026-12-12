#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/backend-go-common.sh"
run_backend_go_tool 'gofmt -s -w $(find . -name "*.go" -not -path "./vendor/*")'
