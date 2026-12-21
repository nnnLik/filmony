#!/usr/bin/env bash
# Move a feature workspace from active/ to archive/active/
set -euo pipefail
slug="${1:?usage: archive-active-slug.sh <feature-slug>}"
root="$(cd "$(dirname "$0")/.." && pwd)"
src="$root/active/$slug"
dst="$root/archive/active/$slug"
if [[ ! -d "$src" ]]; then
  echo "missing: $src" >&2
  exit 1
fi
if [[ -e "$dst" ]]; then
  echo "already archived: $dst" >&2
  exit 1
fi
mkdir -p "$root/archive/active"
mv "$src" "$dst"
echo "archived $slug -> $dst"
