# Monthly digest only — Phase 1

Phase 1 turns off scheduled **weekly** Telegram personal digests in production and documents **monthly** as the sole cron-driven digest.

**Phase 2** (2026-12-29) removed remaining weekly digest code, HTTP routes, in-app UI, and weekly-controversy — see [monthly-digest-only-phase2.md](monthly-digest-only-phase2.md).

## What changed

| Area | Change |
|------|--------|
| Prod cron (homelab) | Weekly `personal-digest weekly` line removed; monthly `0 10 1 * *` kept |
| Docs | `docs/engineering/prod-cron-filmony.md` and related feature docs updated |
| CLI (repo) | `personal-digest weekly` printed deprecation warning (weekly subcommand removed in phase 2) |

## Out of scope (Phase 1)

- Removing weekly digest HTTP/UI or recap APIs (completed in phase 2)
- Rebuilding prod `filmony-backend` solely for CLI deprecation (ships on next deploy)

## Ops checks

- `crontab -l` on homelab: no `personal-digest weekly`; monthly line present
- Mondays: `/opt/filmony/logs/weekly-digest.log` should not receive new cron output
- 1st of month 10:00 UTC: monthly job should still append `monthly-digest.log`

See `.cursor/active/monthly-digest-only-phase1/result.md` for verification evidence.
