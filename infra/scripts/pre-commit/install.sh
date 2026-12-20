#!/usr/bin/env bash
# Install pre-commit into .git/hooks (works with Cursor core.hooksPath dispatcher).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"
cd "$ROOT"

if ! command -v pre-commit >/dev/null 2>&1; then
	echo 'install: pre-commit not found (pip/uv install pre-commit)' >&2
	exit 1
fi

HOOKS_DIR="$ROOT/.git/hooks"
mkdir -p "$HOOKS_DIR"

# Cannot use `pre-commit install` when core.hooksPath is set; template into .git/hooks instead.
pre-commit init-templatedir "$HOOKS_DIR" -t pre-commit -t pre-push -c .pre-commit-config.yaml

if [[ -f "$HOOKS_DIR/hooks/pre-commit" ]]; then
	mv -f "$HOOKS_DIR/hooks/pre-commit" "$HOOKS_DIR/pre-commit"
fi
if [[ -f "$HOOKS_DIR/hooks/pre-push" ]]; then
	mv -f "$HOOKS_DIR/hooks/pre-push" "$HOOKS_DIR/pre-push"
fi
rmdir "$HOOKS_DIR/hooks" 2>/dev/null || true

chmod +x "$HOOKS_DIR/pre-commit" "$HOOKS_DIR/pre-push"

pre-commit install-hooks -c .pre-commit-config.yaml

echo "pre-commit: installed .git/hooks/pre-commit and pre-push (Cursor dispatcher will chain these)." >&2
