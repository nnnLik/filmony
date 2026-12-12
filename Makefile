DC = docker compose -f docker-compose.yml
APP = filmony-backend
WORKER = filmony-worker
BACKEND_SERVICE = backend
DLOG = docker logs -f -n 50

BACKEND_GO_DIR = backend-go
BACKEND_GO_IMAGE = filmony-go

.PHONY: start build up down backend-restart make-migration migrate backend-format backend-lint backend-fix backend-test backend-test-unit backend-test-integration backend-test-one backend-security-audit frontend-security-audit security-audit fixtures-load sync-reactions-rustfs celery-worker-logs worker-logs backfill-film-gamification-metadata backfill-film-tmdb-metadata backfill-film-cast diagnose-film-tmdb-metadata seed-letterboxd-top-500 seed-oscars seed-collections seed-achievements backfill-achievements sync-film-award-badges backend-go-build backend-go-mod backend-go-sqlc backend-go-lint backend-go-vuln-check backend-go-run-api backend-go-docker-dev backend-go-docker-prod backend-go-up backend-go-down backend-go-logs-api

start: build up

build:
	$(DC) build

up:
	$(DC) up -d

down:
	$(DC) down

backend-restart:
	$(DC) restart $(BACKEND_SERVICE)

migrate:
	$(DC) exec -T $(BACKEND_SERVICE) filmony-cli migrate up

make-migration:
	@test -n "$(msg)" || (echo 'usage: make make-migration msg=short_description' >&2; exit 1)
	bash scripts/go-new-sql-migration.sh "$(msg)"

backend-lint:
	bash scripts/backend-go-lint.sh

backend-format:
	bash scripts/backend-go-format.sh

backend-fix:
	bash scripts/backend-go-fix.sh

backend-test:
	bash scripts/backend-go-test.sh all

backend-test-unit:
	bash scripts/backend-go-test.sh unit

backend-test-integration:
	bash scripts/backend-go-test.sh integration

backend-test-one:
	@test -n "$(target)" || (echo 'usage: make backend-test-one target=./tests/integration/...' >&2; exit 1)
	bash scripts/backend-go-test.sh one "$(target)"

backend-security-audit:
	bash scripts/security-audit-backend.sh

frontend-security-audit:
	bash scripts/security-audit-frontend.sh

security-audit: backend-security-audit frontend-security-audit

logs:
	$(DLOG) $(APP)

worker-logs:
	$(DLOG) $(WORKER)

fixtures-load:
	@if [ -z "$(file)" ]; then bash scripts/load-fixtures.sh; else bash scripts/load-fixtures.sh "$(file)"; fi

ENV_FILE ?= vars/.env.development
WITH_DB ?= 0
COMPOSE_PG_PORT ?= 15432
SKIP_DATABASE_URL_HOST_REWRITE ?= 0
ARGS ?=
sync-reactions-rustfs:
	WITH_DB=$(WITH_DB) COMPOSE_PG_PORT=$(COMPOSE_PG_PORT) SKIP_DATABASE_URL_HOST_REWRITE=$(SKIP_DATABASE_URL_HOST_REWRITE) \
	  bash scripts/sync-reactions-rustfs.sh $(ARGS)

celery-worker-logs: worker-logs

backfill-film-gamification-metadata:
	bash scripts/backend-manage.sh backfill-film-gamification-metadata $(ARGS)

backfill-film-tmdb-metadata:
	bash scripts/backend-manage.sh backfill-film-tmdb-metadata $(ARGS)

backfill-film-cast:
	bash scripts/backend-manage.sh backfill-film-cast $(ARGS)

diagnose-film-tmdb-metadata:
	bash scripts/backend-manage.sh diagnose-film-tmdb-metadata $(ARGS)

seed-letterboxd-top-500:
	bash scripts/backend-manage.sh seed-letterboxd-top-500 $(ARGS)

seed-oscars:
	bash scripts/backend-manage.sh seed-oscars $(ARGS)

seed-collections: seed-letterboxd-top-500 seed-oscars

seed-achievements:
	bash scripts/backend-manage.sh seed-achievements $(ARGS)

backfill-achievements:
	bash scripts/backend-manage.sh backfill-achievements $(ARGS)

sync-film-award-badges:
	bash scripts/backend-manage.sh sync-film-award-badges $(ARGS)

backend-go-mod:
	cd $(BACKEND_GO_DIR) && go mod tidy

backend-go-sqlc:
	cd $(BACKEND_GO_DIR) && go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0 generate

backend-go-build:
	cd $(BACKEND_GO_DIR) && go build ./...

BACKEND_GO_TEST_URL ?= postgresql://filmony:filmony@homelab-postgres:5432/filmony_test
BACKEND_GO_REDIS_URL ?= redis://homelab-redis:6379/0

backend-go-test-integration: backend-test-integration

backend-go-lint: backend-lint

backend-go-vuln-check:
	bash scripts/security-audit-backend.sh

backend-go-run-api:
	cd $(BACKEND_GO_DIR) && go run ./cmd/filmony-api

backend-go-docker-dev:
	docker build -f $(BACKEND_GO_DIR)/Dockerfile --target dev -t $(BACKEND_GO_IMAGE):dev $(BACKEND_GO_DIR)

backend-go-docker-prod:
	docker build -f $(BACKEND_GO_DIR)/Dockerfile --target prod -t $(BACKEND_GO_IMAGE):prod $(BACKEND_GO_DIR)

backend-go-up:
	$(DC) up -d --build backend worker

backend-go-down:
	$(DC) stop backend worker

backend-go-logs-api:
	$(DLOG) $(APP)
