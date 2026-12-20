# Filmony production cron (homelab)

**Host:** `homelab` (`/opt/filmony`)
**Timezone:** UTC
**Runtime:** Go — `filmony-backend` (`filmony-api`) + `filmony-worker` (Asynq). **No Celery / Python.**

| Schedule (UTC) | Command | Purpose |
|----------------|---------|---------|
| `0 */6 * * *` | `/opt/homelab-infra/scripts/backup-all-databases.sh` | Homelab DB backups |
| `0 4 * * *` | `docker exec filmony-backend filmony-cli achievements recalculate-rarity >>/opt/filmony/logs/achievement-rarity.log 2>&1` | Achievement rarity snapshots |
| `0 10 * * 1` | `docker exec filmony-backend filmony-cli personal-digest weekly >>/opt/filmony/logs/weekly-digest.log 2>&1` | Weekly personal Telegram digest |
| `0 10 1 * *` | `docker exec filmony-backend filmony-cli personal-digest monthly >>/opt/filmony/logs/monthly-digest.log 2>&1` | Monthly personal stats teaser |
| `*/5 * * * *` | `docker exec filmony-backend filmony-cli media-news poll >>/opt/filmony/logs/media-news-poll.log 2>&1` | Optional RSS poll; worker self-schedule is primary |

## Logs

- `/opt/filmony/logs/weekly-digest.log`
- `/opt/filmony/logs/monthly-digest.log`
- `/opt/filmony/logs/achievement-rarity.log`

## Removed

- Celery `filmony-celery-worker` and all `celery -A celery_app call …` entries (2026-12-13 Go cutover)
- Watch party expire (`*/15`) — product removed

Design: [personal-digest-redesign spec](../superpowers/specs/2026-08-08-personal-digest-redesign-design.md)
