# Filmony production cron (homelab)

**Host:** `homelab` (`/opt/filmony`)
**Timezone:** UTC
**Runtime:** Go — `filmony-backend` (`filmony-api`) + `filmony-worker` (Asynq). **No Celery / Python.**

| Schedule (UTC) | Command | Purpose |
|----------------|---------|---------|
| `0 */6 * * *` | `/opt/homelab-infra/scripts/backup-all-databases.sh` | Homelab DB backups |
| `0 4 * * *` | `docker exec filmony-backend filmony-cli achievements recalculate-rarity >>/opt/filmony/logs/achievement-rarity.log 2>&1` | Achievement rarity snapshots |
| `0 10 1 * *` | `docker exec filmony-backend filmony-cli personal-digest monthly --username makhm_ra >>/opt/filmony/logs/monthly-digest.log 2>&1` | Monthly personal stats teaser (**canary:** only `makhm_ra` until full rollout; or set `PERSONAL_DIGEST_MONTHLY_ONLY_USERNAMES=makhm_ra` in `vars/.env.production`) |
| `*/5 * * * *` | `docker exec filmony-backend filmony-cli media-news poll >>/opt/filmony/logs/media-news-poll.log 2>&1` | Optional RSS poll; worker self-schedule is primary |

## Logs

- `/opt/filmony/logs/monthly-digest.log`
- `/opt/filmony/logs/achievement-rarity.log`
- `/opt/filmony/logs/weekly-digest.log` — archival (no active cron; last weekly job removed 2026-12-29)

## Removed

- Celery `filmony-celery-worker` and all `celery -A celery_app call …` entries (2026-12-13 Go cutover)
- Watch party expire (`*/15`) — product removed
- Weekly personal digest cron (`0 10 * * 1`, `filmony-cli personal-digest weekly`) — discontinued 2026-12-29; prod Telegram personal digest is **monthly only**. Phase 2 (2026-12-29) also removed weekly digest in-app routes/API and weekly-controversy. Weekly log file is archival only.

The original design specified both weekly and monthly crons — see [personal-digest-redesign spec](../superpowers/specs/2026-08-08-personal-digest-redesign-design.md).
