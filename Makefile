DC = docker compose -f docker-compose.yml
APP = filmony-backend
WORKER = filmony-worker
BACKEND_SERVICE = backend
DLOG = docker logs -f -n 50

BACKEND_GO_DIR = backend-go
BACKEND_GO_IMAGE = filmony-go

.PHONY: start build up down backend-restart make-migration migrate backend-format backend-lint backend-fix backend-test backend-test-unit backend-test-integration backend-test-one backend-security-audit frontend-security-audit security-audit fixtures-load sync-reactions-rustfs celery-worker-logs backfill-film-gamification-metadata backfill-film-tmdb-metadata backfill-film-cast diagnose-film-tmdb-metadata seed-letterboxd-top-500 seed-oscars seed-collections seed-achievements backfill-achievements sync-film-award-badges backend-go-build backend-go-mod backend-go-sqlc backend-go-lint backend-go-vuln-check backend-go-run-api backend-go-docker-dev backend-go-docker-prod backend-go-up backend-go-down backend-go-logs-api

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

backend-test:
	cd $(BACKEND_GO_DIR) && go test ./...

backend-test-integration:
	cd $(BACKEND_GO_DIR) && go test ./tests/integration/... -count=1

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
	bash -c 'set -euo pipefail; \
	  if [[ "$(WITH_DB)" == "1" || "$(WITH_DB)" == "true" || "$(WITH_DB)" == "yes" ]]; then \
	    test -f "$(ENV_FILE)" || { echo "sync WITH_DB=1: нет файла $(ENV_FILE)" >&2; exit 1; }; \
	    set -a; . "./$(ENV_FILE)"; set +a; \
	    if [[ "$(SKIP_DATABASE_URL_HOST_REWRITE)" != "1" && "$${DATABASE_URL:-}" == *"@homelab-postgres:5432"* ]]; then \
	      export DATABASE_URL="$${DATABASE_URL//@homelab-postgres:5432/@127.0.0.1:$(COMPOSE_PG_PORT)/}"; \
	      echo "sync WITH_DB=1: DATABASE_URL -> 127.0.0.1:$(COMPOSE_PG_PORT) для запуска с хоста" >&2; \
	    fi; \
	    DB_FLAG=--sync-db; \
	  else \
	    DB_FLAG=; \
	  fi; \
	  export RUSTFS_ENDPOINT="$${RUSTFS_ENDPOINT:-http://127.0.0.1:7900}"; \
	  export RUSTFS_ACCESS_KEY="$${RUSTFS_ACCESS_KEY:-rustfsadmin}"; \
	  export RUSTFS_SECRET_KEY="$${RUSTFS_SECRET_KEY:-rustfsadmin}"; \
	  export RUSTFS_BUCKET="$${RUSTFS_BUCKET:-filmony-reactions}"; \
	  uv run --project backend python scripts/upload_reactions_to_rustfs.py $$DB_FLAG $(ARGS)'

backfill-film-gamification-metadata:
	@DRY=$${DRY_RUN:+--dry-run}; \
	FRC=$${FORCE:+--force}; \
	LIM=$${LIMIT:+--limit $$LIMIT}; \
	SKP_STAFF=$${SKIP_STAFF:+--skip-staff}; \
	SKP_SEQ=$${SKIP_SEQUELS:+--skip-sequels}; \
	SLE=$${SLEEP:+--sleep $$SLEEP}; \
	$(DC) exec -T $(BACKEND_SERVICE) filmony-cli version >/dev/null || true; echo 'manage_* scripts: use git archive/python-backend' >&2; exit 1
	$(APP) python src/manage_backfill_film_gamification_metadata.py \
	  $$DRY $$FRC $$LIM $$SKP_STAFF $$SKP_SEQ $$SLE $(ARGS)

backfill-film-tmdb-metadata:
	@DRY=$${DRY_RUN:+--dry-run}; \
	FRC=$${FORCE:+--force}; \
	FOG=$${FORCE_OVERWRITE:+--force-overwrite-gamification}; \
	LIM=$${LIMIT:+--limit $$LIMIT}; \
	KP_IMDB=$${ALLOW_KP_IMDB_LOOKUP:+--allow-kp-imdb-lookup}; \
	SLE=$${SLEEP:+--sleep $$SLEEP}; \
	$(AEXEC_NO_TTY) $(APP) python src/manage_backfill_film_tmdb_metadata.py \
	  $$DRY $$FRC $$FOG $$LIM $$KP_IMDB $$SLE $(ARGS)

backfill-film-cast:
	@DRY=$${DRY_RUN:+--dry-run}; \
	LIM=$${LIMIT:+--limit $$LIMIT}; \
	SLE=$${SLEEP:+--sleep $$SLEEP}; \
	CON=$${CONCURRENCY:+--concurrency $$CONCURRENCY}; \
	$(AEXEC_NO_TTY) $(APP) python src/manage_backfill_film_cast.py \
	  $$DRY $$LIM $$SLE $$CON $(ARGS)

diagnose-film-tmdb-metadata:
	$(AEXEC_NO_TTY) $(APP) python src/manage_diagnose_film_tmdb_metadata.py $(ARGS)

seed-letterboxd-top-500:
	@DRY=$${DRY_RUN:+--dry-run}; \
	LIM=$${LIMIT:+--limit $$LIMIT}; \
	SLE=$${SLEEP:+--sleep $$SLEEP}; \
	$(AEXEC_NO_TTY) $(APP) python src/manage_seed_letterboxd_top_500.py $$DRY $$LIM $$SLE $(ARGS)

seed-oscars:
	@DRY=$${DRY_RUN:+--dry-run}; \
	LIM=$${LIMIT:+--limit $$LIMIT}; \
	SLE=$${SLEEP:+--sleep $$SLEEP}; \
	YEAR=$${YEAR:+--year $$YEAR}; \
	$(AEXEC_NO_TTY) $(APP) python src/manage_seed_oscars.py $$YEAR $$DRY $$LIM $$SLE $(ARGS)

seed-collections: seed-letterboxd-top-500 seed-oscars

seed-achievements:
	@DRY=$${DRY_RUN:+--dry-run}; \
	$(AEXEC_NO_TTY) $(APP) python src/manage_seed_achievements.py $$DRY $(ARGS)

backfill-achievements:
	@DRY=$${DRY_RUN:+--dry-run}; \
	LIM=$${LIMIT:+--limit $$LIMIT}; \
	$(AEXEC_NO_TTY) $(APP) python src/manage_backfill_achievements.py $$DRY $$LIM $(ARGS)

sync-film-award-badges:
	@DRY=$${DRY_RUN:+--dry-run}; \
	$(AEXEC_NO_TTY) $(APP) python src/manage_sync_film_award_badges.py $$DRY $(ARGS)

backend-go-mod:
	cd $(BACKEND_GO_DIR) && go mod tidy

backend-go-sqlc:
	cd $(BACKEND_GO_DIR) && go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0 generate

backend-go-build:
	cd $(BACKEND_GO_DIR) && go build ./...

BACKEND_GO_TEST_URL ?= postgresql://filmony:filmony@homelab-postgres:5432/filmony_test
BACKEND_GO_REDIS_URL ?= redis://homelab-redis:6379/0

backend-go-test-integration: backend-test-integration

backend-go-lint:
	cd $(BACKEND_GO_DIR) && golangci-lint run ./...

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
