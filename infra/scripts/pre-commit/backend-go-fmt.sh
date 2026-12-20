#!/usr/bin/env bash
set -euo pipefail
[[ $# -eq 0 ]] && exit 0
# shellcheck disable=SC1091
source "$(dirname "$0")/common.sh"
precommit_backend_go_env
gofmt -s -w "$@"
