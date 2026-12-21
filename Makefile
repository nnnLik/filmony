DC = docker compose -f docker-compose.yml
APP = filmony-backend
WORKER = filmony-worker
BACKEND_SERVICE = backend
DLOG = docker logs -f -n 50

BACKEND_GO_DIR = apps/backend-go
BACKEND_GO_IMAGE = filmony-go

HOMELAB_INFRA_ROOT ?= $(HOME)/Projects/github/homelab-infra

.PHONY: start build up down dev-infra-up backend-restart make-migration migrate backend-format backend-lint backend-fix backend-test backend-test-unit backend-test-integration backend-test-one backend-security-audit frontend-security-audit security-audit pre-commit-install pre-commit-run fixtures-load sync-reactions-rustfs celery-worker-logs worker-logs backfill-film-gamification-metadata backfill-film-tmdb-metadata backfill-film-cast diagnose-film-tmdb-metadata seed-letterboxd-top-500 seed-oscars seed-directors seed-collections seed-achievements backfill-achievements sync-film-award-badges backend-go-build backend-go-mod backend-go-sqlc backend-go-lint backend-go-vuln-check backend-go-run-api backend-go-docker-dev backend-go-docker-prod backend-go-up backend-go-down backend-go-logs-api

dev-infra-up:
	bash infra/scripts/ensure-homelab-postgres.sh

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
	bash infra/scripts/go-new-sql-migration.sh "$(msg)"

backend-lint:
	bash infra/scripts/backend-go-lint.sh

backend-format:
	bash infra/scripts/backend-go-format.sh

backend-fix:
	bash infra/scripts/backend-go-fix.sh

backend-test:
	bash infra/scripts/backend-go-test.sh all

backend-test-unit:
	bash infra/scripts/backend-go-test.sh unit

backend-test-integration:
	bash infra/scripts/backend-go-test.sh integration

backend-test-one:
	@test -n "$(target)" || (echo 'usage: make backend-test-one target=./tests/integration/...' >&2; exit 1)
	bash infra/scripts/backend-go-test.sh one "$(target)"

backend-security-audit:
	bash infra/scripts/security-audit-backend.sh

frontend-security-audit:
	bash infra/scripts/security-audit-frontend.sh

security-audit: backend-security-audit frontend-security-audit

pre-commit-install:
	bash infra/scripts/pre-commit/install.sh

pre-commit-run:
	pre-commit run --all-files

logs:
	$(DLOG) $(APP)

worker-logs:
	$(DLOG) $(WORKER)

fixtures-load:
	@if [ -z "$(file)" ]; then bash infra/scripts/load-fixtures.sh; else bash infra/scripts/load-fixtures.sh "$(file)"; fi

ENV_FILE ?= vars/.env.development
WITH_DB ?= 0
COMPOSE_PG_PORT ?= 15432
SKIP_DATABASE_URL_HOST_REWRITE ?= 0
ARGS ?=
sync-reactions-rustfs:
	WITH_DB=$(WITH_DB) COMPOSE_PG_PORT=$(COMPOSE_PG_PORT) SKIP_DATABASE_URL_HOST_REWRITE=$(SKIP_DATABASE_URL_HOST_REWRITE) \
	  bash infra/scripts/sync-reactions-rustfs.sh $(ARGS)

celery-worker-logs: worker-logs

backfill-film-gamification-metadata:
	@DRY=$${DRY_RUN:+--dry-run}; \
	FRC=$${FORCE:+--force}; \
	LIM=$${LIMIT:+--limit $$LIMIT}; \
	SKP_STAFF=$${SKIP_STAFF:+--skip-staff}; \
	SKP_SEQ=$${SKIP_SEQUELS:+--skip-sequels}; \
	SLE=$${SLEEP:+--sleep $$SLEEP}; \
	bash infra/scripts/python-ops.sh manage_backfill_film_gamification_metadata.py \
	  $$DRY $$FRC $$LIM $$SKP_STAFF $$SKP_SEQ $$SLE $(ARGS)

backfill-film-tmdb-metadata:
	@DRY=$${DRY_RUN:+--dry-run}; \
	FRC=$${FORCE:+--force}; \
	FOG=$${FORCE_OVERWRITE:+--force-overwrite-gamification}; \
	LIM=$${LIMIT:+--limit $$LIMIT}; \
	KP_IMDB=$${ALLOW_KP_IMDB_LOOKUP:+--allow-kp-imdb-lookup}; \
	SLE=$${SLEEP:+--sleep $$SLEEP}; \
	bash infra/scripts/python-ops.sh manage_backfill_film_tmdb_metadata.py \
	  $$DRY $$FRC $$FOG $$LIM $$KP_IMDB $$SLE $(ARGS)

backfill-film-cast:
	@DRY=$${DRY_RUN:+--dry-run}; \
	LIM=$${LIMIT:+--limit $$LIMIT}; \
	SLE=$${SLEEP:+--sleep $$SLEEP}; \
	CON=$${CONCURRENCY:+--concurrency $$CONCURRENCY}; \
	bash infra/scripts/python-ops.sh manage_backfill_film_cast.py \
	  $$DRY $$LIM $$SLE $$CON $(ARGS)

diagnose-film-tmdb-metadata:
	bash infra/scripts/python-ops.sh manage_diagnose_film_tmdb_metadata.py $(ARGS)

seed-letterboxd-top-500:
	@DRY=$${DRY_RUN:+--dry-run}; \
	LIM=$${LIMIT:+--limit $$LIMIT}; \
	SLE=$${SLEEP:+--sleep $$SLEEP}; \
	bash infra/scripts/python-ops.sh manage_seed_letterboxd_top_500.py $$DRY $$LIM $$SLE $(ARGS)

seed-oscars:
	@DRY=$${DRY_RUN:+--dry-run}; \
	LIM=$${LIMIT:+--limit $$LIMIT}; \
	SLE=$${SLEEP:+--sleep $$SLEEP}; \
	YEAR=$${YEAR:+--year $$YEAR}; \
	bash infra/scripts/python-ops.sh manage_seed_oscars.py $$YEAR $$DRY $$LIM $$SLE $(ARGS)

seed-directors:
	@DRY=$${DRY_RUN:+--dry-run}; \
	bash infra/scripts/backend-cli.sh collections seed-directors $$DRY $(ARGS)

seed-collections: seed-letterboxd-top-500 seed-oscars

seed-achievements:
	@DRY=$${DRY_RUN:+--dry-run}; \
	bash infra/scripts/python-ops.sh manage_seed_achievements.py $$DRY $(ARGS)

backfill-achievements:
	@DRY=$${DRY_RUN:+--dry-run}; \
	LIM=$${LIMIT:+--limit $$LIMIT}; \
	bash infra/scripts/python-ops.sh manage_backfill_achievements.py $$DRY $$LIM $(ARGS)

sync-film-award-badges:
	@DRY=$${DRY_RUN:+--dry-run}; \
	bash infra/scripts/python-ops.sh manage_sync_film_award_badges.py $$DRY $(ARGS)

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
	bash infra/scripts/security-audit-backend.sh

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
