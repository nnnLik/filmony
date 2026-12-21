# filmony-api (Go) — routes & cutover status

**Cutover:** Python FastAPI backend is **removed**; production API is **Go only** (`apps/backend-go`, `filmony-api`). Parity tracking against Python is **retired** (completed 2026).

## Where routes live

- Registration: [`apps/backend-go/internal/transport/http/api/register.go`](../../apps/backend-go/internal/transport/http/api/register.go)
- OpenAPI / manual checks: integration tests under `apps/backend-go/tests/integration/`

## Verification

```bash
make backend-test-integration
cd apps/backend-go && go test ./internal/transport/http/api/ -run TestNativeGETRoutesNot501
```

## Historical design

- Rewrite design: [`docs/superpowers/specs/2026-12-11-backend-go-rewrite-design.md`](../superpowers/specs/2026-12-11-backend-go-rewrite-design.md)
- Runbook (ops): [`go-cutover-runbook.md`](./go-cutover-runbook.md)
