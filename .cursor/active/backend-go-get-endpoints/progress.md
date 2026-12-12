# backend-go-get-endpoints — progress

Status: `in_progress`

## 2026-12-12
- Added integration tests: `get_catalog_test.go`, `get_films_test.go`
- Implemented catalog browse/detail/community/following-ratings packages and HTTP handlers
- Implemented film detail, community cards, following-ratings, collections endpoints
- Verification: `go test ./internal/transport/http/api/ -run TestNativeGETRoutesNot501` OK; `go test -tags=integration ./tests/integration/... -count=0` compiles
- `make backend-go-test-integration` skipped: Postgres host `homelab-postgres` unreachable from Docker backend container in this environment