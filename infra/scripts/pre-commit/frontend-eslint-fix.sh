#!/usr/bin/env bash
set -euo pipefail
[[ $# -eq 0 ]] && exit 0
# shellcheck disable=SC1091
source "$(dirname "$0")/common.sh"
precommit_frontend_ensure_deps

paths=()
for f in "$@"; do
	case "$f" in
	apps/frontend/*) paths+=("${f#apps/frontend/}") ;;
	*) paths+=("$f") ;;
	esac
done
npx eslint --fix "${paths[@]}"
