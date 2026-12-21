# Plan: friends-only-gatekeeping

1. DB: `gate_access_request` model + migration.
2. Auth: `ResolveTelegramAuthService` — member vs gate pending; gate JWT (`typ=gate_session`).
3. Gate API: status + request-cool; deps `get_current_gate_request`.
4. Admin API on `/api/me/gate-access-requests` with `RequireDeveloper`.
5. `ApproveGateAccessRequestService` — promote to User, `SendBotMessage.send_photo` with `assets/gate/approved.jpg`.
6. `FilterMutualPartnerIdsService` — all candidate user ids (minus self).
7. Disable subscription create/delete (403).
8. Frontend auth `gate_pending`, `GatePendingScreen`, bootstrap probe split.
9. `GateAccessAdminSection` in developer settings.
10. Remove/hide subscription UI routes and CTAs.
11. Tests integration + unit.
