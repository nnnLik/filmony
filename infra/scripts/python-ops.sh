#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
WORKTREE_ROOT="$ROOT/.worktrees/python-backend"
BRANCH="${PYTHON_BACKEND_BRANCH:-archive/python-backend}"
SCRIPT="${1:-}"
shift || true

if [[ -z "$SCRIPT" ]]; then
	echo 'usage: python-ops.sh <manage_script.py> [args...]' >&2
	exit 1
fi

case "$SCRIPT" in
manage_*.py) ;;
*)
	echo "python-ops.sh: expected manage_*.py script name, got: $SCRIPT" >&2
	exit 1
	;;
esac

mkdir -p "$(dirname "$WORKTREE_ROOT")"
if [[ ! -d "$WORKTREE_ROOT" ]]; then
	git -C "$ROOT" worktree add "$WORKTREE_ROOT" "$BRANCH"
elif [[ ! -f "$WORKTREE_ROOT/backend/Dockerfile" ]]; then
	echo "python-ops.sh: worktree at $WORKTREE_ROOT is incomplete; remove it and retry" >&2
	exit 1
fi

COMPOSE=(docker compose -f "$ROOT/docker-compose.yml" -f "$ROOT/infra/compose/docker-compose.python-ops.yml" --profile tools)
exec "${COMPOSE[@]}" run --rm -T python-ops python "src/$SCRIPT" "$@"