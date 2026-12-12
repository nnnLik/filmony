#!/usr/bin/env bash
set -euo pipefail
NAME="${1:-}"
shift || true
if [[ -z "$NAME" ]]; then
	echo 'usage: backend-manage.sh <command-name>' >&2
	exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

case "$NAME" in
achievements-recalculate-rarity)
	exec bash "$SCRIPT_DIR/backend-cli.sh" achievements recalculate-rarity "$@"
	;;
backfill-film-gamification-metadata)
	exec bash "$SCRIPT_DIR/python-ops.sh" manage_backfill_film_gamification_metadata.py "$@"
	;;
backfill-film-tmdb-metadata)
	exec bash "$SCRIPT_DIR/python-ops.sh" manage_backfill_film_tmdb_metadata.py "$@"
	;;
backfill-film-cast)
	exec bash "$SCRIPT_DIR/python-ops.sh" manage_backfill_film_cast.py "$@"
	;;
diagnose-film-tmdb-metadata)
	exec bash "$SCRIPT_DIR/python-ops.sh" manage_diagnose_film_tmdb_metadata.py "$@"
	;;
seed-letterboxd-top-500)
	exec bash "$SCRIPT_DIR/python-ops.sh" manage_seed_letterboxd_top_500.py "$@"
	;;
seed-oscars)
	exec bash "$SCRIPT_DIR/python-ops.sh" manage_seed_oscars.py "$@"
	;;
seed-achievements)
	exec bash "$SCRIPT_DIR/python-ops.sh" manage_seed_achievements.py "$@"
	;;
backfill-achievements)
	exec bash "$SCRIPT_DIR/python-ops.sh" manage_backfill_achievements.py "$@"
	;;
sync-film-award-badges)
	exec bash "$SCRIPT_DIR/python-ops.sh" manage_sync_film_award_badges.py "$@"
	;;
*)
	echo "backend-manage: unknown command: $NAME" >&2
	exit 1
	;;
esac