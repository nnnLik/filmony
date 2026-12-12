#!/usr/bin/env bash
set -euo pipefail
NAME="${1:-}"
shift || true
if [[ -z "$NAME" ]]; then
	echo 'usage: backend-manage.sh <command-name>' >&2
	exit 1
fi

case "$NAME" in
achievements-recalculate-rarity)
	exec bash "$(dirname "$0")/backend-cli.sh" achievements recalculate-rarity "$@"
	;;
*)
	echo "backend-manage: $NAME is not ported to filmony-cli yet (backend-go)." >&2
	exit 1
	;;
esac
