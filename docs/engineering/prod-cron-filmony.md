# Filmony production cron (homelab)

**Host:** `homelab` (`/opt/filmony`)  
**Timezone:** UTC

**Planned (Go cutover):** Celery `call` jobs move to `filmony-cli` via the same crontab; remove `tasks.watch_party.end_expired_watch_parties`. See [`docs/superpowers/specs/2026-12-11-backend-go-rewrite-design.md`](../superpowers/specs/2026-12-11-backend-go-rewrite-design.md).

## Active jobs

| Schedule (UTC) | Command | Purpose |
|----------------|---------|---------|
| `0 */6 * * *` | `backup-all-databases.sh` | Homelab DB backups |
| `0 10 * * 1` | `docker exec -w /opt/app filmony-celery-worker celery -A celery_app call tasks.personal_digest.send_weekly_personal_digests >>/var/log/filmony-weekly-digest.log 2>&1` | Weekly personal + friends Telegram digest |
| `0 10 1 * *` | `docker exec -w /opt/app filmony-celery-worker celery -A celery_app call tasks.personal_digest.send_monthly_personal_digests >>/var/log/filmony-monthly-digest.log 2>&1` | Monthly personal stats Telegram teaser |
| `0 4 * * *` | `docker exec -w /opt/app filmony-celery-worker celery -A celery_app call tasks.achievement_rarity.recalculate_achievement_rarity >>/var/log/filmony-achievement-rarity.log 2>&1` | Achievement rarity snapshots |
| `*/15 * * * *` | `docker exec -w /opt/app filmony-celery-worker celery -A celery_app call tasks.watch_party.end_expired_watch_parties >>/opt/filmony/logs/watch-party-expire.log 2>&1` | End watch parties past TTL |

## Logs

- `/var/log/filmony-weekly-digest.log`
- `/var/log/filmony-monthly-digest.log`
- `/var/log/filmony-achievement-rarity.log`
- `/opt/filmony/logs/watch-party-expire.log`
- `/opt/homelab-pg-backup.log`

## Manual invoke

```bash
ssh homelab 'cd /opt/filmony && docker compose exec -T -w /opt/app filmony-celery-worker celery -A celery_app call tasks.personal_digest.send_weekly_personal_digests'
ssh homelab 'cd /opt/filmony && docker compose exec -T -w /opt/app filmony-celery-worker celery -A celery_app call tasks.personal_digest.send_monthly_personal_digests'
ssh homelab 'cd /opt/filmony && docker compose exec -T -w /opt/app filmony-celery-worker celery -A celery_app call tasks.watch_party.end_expired_watch_parties'
```

## Removed (2026-08-08)

- Subscribed activity digest (6h)
- Weekly controversy standalone digest
- Oscar seed cron
- Film award badges sync cron

Design: [personal-digest-redesign spec](../superpowers/specs/2026-08-08-personal-digest-redesign-design.md)
