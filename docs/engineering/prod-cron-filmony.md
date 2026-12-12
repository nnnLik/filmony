# Filmony production cron (homelab)

**Host:** `homelab` (`/opt/filmony`)  
**Timezone:** UTC

**Target after Go cutover** (container `filmony-backend` runs `filmony-cli`):

| Schedule (UTC) | Command |
|----------------|---------|
| `0 10 * * 1` | `docker exec filmony-backend filmony-cli personal-digest weekly` |
| `0 10 1 * *` | `docker exec filmony-backend filmony-cli personal-digest monthly` |
| `0 4 * * *` | `docker exec filmony-backend filmony-cli achievements recalculate-rarity` |

Do not switch the live crontab until those CLI commands persist data (they are still stubs). See [`go-cutover-runbook.md`](go-cutover-runbook.md).

## Active jobs

| Schedule (UTC) | Command | Purpose |
|----------------|---------|---------|
| `0 */6 * * *` | `backup-all-databases.sh` | Homelab DB backups |
| `0 10 * * 1` | `docker exec -w /opt/app filmony-celery-worker celery -A celery_app call tasks.personal_digest.send_weekly_personal_digests >>/var/log/filmony-weekly-digest.log 2>&1` | Weekly personal + friends Telegram digest |
| `0 10 1 * *` | `docker exec -w /opt/app filmony-celery-worker celery -A celery_app call tasks.personal_digest.send_monthly_personal_digests >>/var/log/filmony-monthly-digest.log 2>&1` | Monthly personal stats Telegram teaser |
| `0 4 * * *` | `docker exec -w /opt/app filmony-celery-worker celery -A celery_app call tasks.achievement_rarity.recalculate_achievement_rarity >>/var/log/filmony-achievement-rarity.log 2>&1` | Achievement rarity snapshots |

## Logs

- `/var/log/filmony-weekly-digest.log`
- `/var/log/filmony-monthly-digest.log`
- `/var/log/filmony-achievement-rarity.log`
- `/opt/homelab-pg-backup.log`

## Manual invoke

```bash
ssh homelab 'cd /opt/filmony && docker compose exec -T -w /opt/app filmony-celery-worker celery -A celery_app call tasks.personal_digest.send_weekly_personal_digests'
ssh homelab 'cd /opt/filmony && docker compose exec -T -w /opt/app filmony-celery-worker celery -A celery_app call tasks.personal_digest.send_monthly_personal_digests'
```

## Removed (2026-12-12)

- Watch party expire (`*/15` `tasks.watch_party.end_expired_watch_parties`) — product removed; see [`docs/features/remove-watch-parties-playback.md`](../features/remove-watch-parties-playback.md).

## Removed (2026-08-08)

- Subscribed activity digest (6h)
- Weekly controversy standalone digest
- Oscar seed cron
- Film award badges sync cron

Design: [personal-digest-redesign spec](../superpowers/specs/2026-08-08-personal-digest-redesign-design.md)
