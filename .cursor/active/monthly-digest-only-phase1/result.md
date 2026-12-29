# Result: monthly-digest-only-phase1

**Status:** complete

## Implemented

- Removed the weekly personal-digest cron job from homelab production crontab (user `nnnlik`); monthly job unchanged.
- Updated engineering and feature docs to describe monthly-only scheduled Telegram digest; weekly cron listed as removed/deprecated.
- Deprecated `filmony-cli personal-digest weekly` in repo: stderr warning before execution; `monthly` and help text clarify prod schedule is monthly-only.

## Changed files

- `apps/backend-go/cmd/filmony-cli/cmd/personal_digest.go`
- `docs/engineering/prod-cron-filmony.md`
- `docs/features/personal-digest-redesign.md`
- `docs/features/monthly-recap.md`
- `docs/features/monthly-digest-only-phase1.md` (new)
- `.cursor/features/monthly-digest-only-phase1/feature.md`
- `.cursor/active/monthly-digest-only-phase1/{plan,progress,result}.md`

## Verification

**Production crontab (before weekly line):**

```text
0 10 * * 1 docker exec filmony-backend filmony-cli personal-digest weekly >>/opt/filmony/logs/weekly-digest.log 2>&1
```

**Live homelab grep (after):**

```text
0 10 1 * * docker exec filmony-backend filmony-cli personal-digest monthly >>/opt/filmony/logs/monthly-digest.log 2>&1
```

- `crontab -l | grep -c "personal-digest weekly"` → **0**
- Local CLI without `DATABASE_URL`: stderr shows
  `deprecated: weekly personal digest cron removed; command will be removed in a future release; use monthly or in-app /me/recap`
  then `DATABASE_URL required` (exit 1; no Telegram send).
- Prod container binary **not** rebuilt; CLI deprecation ships with the next `filmony-backend` deploy. Cron removal is live now.
- Evidence log: `/tmp/filmony-phase1-verify.txt` (2026-12-29).

## Limitations and next steps

- CLI deprecation warning is **not** on the current prod image until the next backend deploy; weekly cron will not run regardless.
- Weekly digest API and in-app `/me/recap` weekly paths remain (Phase 2 scope).
- After deploy, confirm `filmony-cli personal-digest weekly` inside the container prints the deprecation line.
- **Forward check:** on the Monday after closeout, `weekly-digest.log` should not grow from cron.
- **Known non-blocking:** live crontab has no media-news poll line though docs still list it; duplicate backup cron lines pre-existed; historical superpowers spec (`2026-12-11-backend-go-rewrite-design.md`) not rewritten in this phase.
- **HOT:** skipped per plan (two `in_progress` slots already used).
