# Plan: monthly-digest-only-phase1

## 1. Production crontab (homelab)

**Reference:** `docs/engineering/prod-cron-filmony.md` — host `homelab`, TZ UTC, path `/opt/filmony`.

1. SSH to homelab; backup current crontab: `crontab -l > ~/crontab-backup-$(date -u +%Y%m%d).txt`
2. Edit crontab (`crontab -e`) and **remove** the weekly line:
   - `0 10 * * 1` — `docker exec filmony-backend filmony-cli personal-digest weekly >>/opt/filmony/logs/weekly-digest.log 2>&1`
3. **Keep** monthly line:
   - `0 10 1 * *` — `docker exec filmony-backend filmony-cli personal-digest monthly >>/opt/filmony/logs/monthly-digest.log 2>&1`
4. Verify: `crontab -l` — no `personal-digest weekly`; monthly present.
5. Optional: note in ops runbook that `/opt/filmony/logs/weekly-digest.log` is no longer appended (file may remain).

## 2. Documentation updates

| File | Change |
|------|--------|
| `docs/engineering/prod-cron-filmony.md` | Drop weekly row from active table; add under **Removed** (or deprecated) with date; clarify monthly-only Telegram schedule |
| `docs/superpowers/specs/2026-12-11-backend-go-rewrite-design.md` | Cron table: remove or footnote weekly personal-digest line if still listed as prod |
| `docs/features/engaging-digest-notifications.md` | State weekly Telegram cron is off; friends block still exists for API/legacy weekly in-app path until Phase 2 |
| `docs/features/social-depth-pack.md` | Same: weekly Telegram via cron deprecated; weekly digest content may still be built for API |

Add on closeout: `docs/features/monthly-digest-only-phase1.md` (ship doc).

## 3. CLI deprecation

**File:** `apps/backend-go/cmd/filmony-cli/cmd/personal_digest.go`

- `personal-digest weekly`: emit stderr warning (e.g. deprecated, prod cron disabled, use `monthly` for scheduled sends); keep `RunWeeklyBatch` callable for manual ops.
- Update `personalDigestCmd` / weekly `Short` strings to mention deprecation.
- `personal-digest monthly`: no behavior change.
- Optional: unit test in `tests/unit/` for deprecation message on weekly subcommand if we add a testable hook; otherwise manual verify.

## 4. Verification

- **Cron:** After next Monday UTC 10:00, confirm no new lines in `weekly-digest.log` (or job absent from logs).
- **Monthly:** On 1st of month (or manual `docker exec filmony-backend filmony-cli personal-digest monthly`), batch completes and `monthly-digest.log` updates.
- **CLI:** Local or in container: `filmony-cli personal-digest weekly` shows warning; `monthly` runs without new warning.
- **API:** Hit existing weekly digest/recap endpoint for a test user — 200 + expected JSON (integration test or manual).
- **Lint/tests:** If Go changes: `make backend-test-unit` (and integration only if handlers touched — not expected in Phase 1).

## 5. Rollback

1. Restore weekly crontab line from backup (`crontab -e` or `crontab ~/crontab-backup-*.txt`).
2. Revert doc commits in filmony repo.
3. Revert CLI deprecation commit; redeploy `filmony-backend` image if already shipped.
4. Confirm Monday run writes to `weekly-digest.log` again.
