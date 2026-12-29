# Monthly-only personal digest (Phase 1)

## Scope

- **Production cron:** Remove the weekly personal Telegram digest schedule on homelab (`0 10 * * 1` → `filmony-cli personal-digest weekly`). Keep monthly (`0 10 1 * *` → `personal-digest monthly`).
- **Docs:** Align engineering cron doc and any references that still list weekly prod cron as active.
- **CLI:** Deprecate `filmony-cli personal-digest weekly` (visible warning; command remains for emergency/manual until Phase 2 removal). Document that monthly is the supported scheduled channel.

## Out of scope (Phase 2+)

- Removing weekly personal digest HTTP/API (`GET /api/...` weekly recap/digest) or in-app weekly UI.
- Deleting `RunWeeklyBatch`, Asynq type `tasks.personal_digest.send_weekly_personal_digests`, or weekly builder code.
- Removing the `personal-digest weekly` cobra subcommand entirely.
- Changing monthly digest content, delivery rules, or user notification preferences.

## Acceptance criteria

- Homelab prod crontab no longer runs weekly personal digest; monthly line unchanged and still documented.
- `docs/engineering/prod-cron-filmony.md` reflects monthly-only scheduled digests (weekly row removed or moved to “removed/deprecated”; weekly log note optional).
- Running `filmony-cli personal-digest weekly` prints a deprecation notice; `personal-digest monthly` unchanged.
- Weekly API and in-app weekly flows still work (smoke or existing tests unchanged).
- Feature closeout artifacts (`result.md`, `docs/features/monthly-digest-only-phase1.md`, action-log) completed in a follow-up step — not part of this file write.
