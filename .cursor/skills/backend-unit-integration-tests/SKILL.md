---
name: backend-unit-integration-tests
description: >-
  Classifies and writes Go backend tests as unit or integration under
  apps/backend-go/tests/unit vs tests/integration, with Make/CI targets.
  Use when adding or moving backend tests or choosing unit vs integration.
---

# Backend Unit vs Integration Tests (Go)

Rule: [`.cursor/rules/backend-unit-integration-tests.mdc`](../../rules/backend-unit-integration-tests.mdc)  
Design spec (historical): [`docs/superpowers/specs/2026-08-04-backend-unit-integration-test-split-design.md`](../../../docs/superpowers/specs/2026-08-04-backend-unit-integration-test-split-design.md)

## When to use

- Adding or moving a test under `apps/backend-go/tests/`
- Choosing unit vs integration for handlers, domain logic, or SQL
- Running fast local loops vs full DB/HTTP coverage

## Workflow checklist

1. **Identify signals** — does the test need Postgres, `support.Harness`, or HTTP against registered routes?
2. **Classify** — any integration signal → `tests/integration/`; pure logic only → `tests/unit/`; if unsure → integration.
3. **Pick path** — mirror domain, e.g. `tests/integration/post_auth_telegram_test.go`.
4. **Run** — `make backend-test-unit`, `make backend-test-integration`, or `make backend-test` before merge.

## Decision checklist

**Integration** when **any** of:

- [ ] Uses integration `support.New(t)` harness or `DATABASE_TEST_URL`
- [ ] HTTP route test (real router + DB)
- [ ] Goose/schema-dependent behavior

**Unit** only when **all** of:

- [ ] No Postgres, no HTTP server, no harness
- [ ] Deterministic with stubs for external deps

## Where to put the file

```
apps/backend-go/tests/
├── integration/
│   ├── support/       # harness, helpers
│   └── *_test.go
└── unit/
    └── **/*_test.go
```

## Commands

| Command | When |
|---------|------|
| `make backend-test-unit` | Fast, no DB |
| `make backend-test-integration` | Full API + DB |
| `make backend-test-one target=./tests/integration/foo_test.go` | Single package/file |
| `make backend-test` | Pre-merge |

From `apps/backend-go` on host (with env): `go test -tags=integration ./tests/integration/...`