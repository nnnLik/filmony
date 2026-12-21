# GET endpoints — Python → Go (exact copy)

**Цель:** ответы JSON и SQL-reads как в FastAPI. **Без прокси.** Трафик на Go не переключаем — сверка параллельно.

**Всего GET в Python:** ~96 под `/api` + `/`, `/health`, `/health/ready`.

## Статус

| Статус | Маршруты |
|--------|----------|
| **Нативно** | `/`, `/health`, `/health/ready`, `/api/hello`, `/api/me`, `/api/me/streak`, `/api/me/developer-mode`, `/api/me/feature-flags`, `/api/me/weekly-controversy` (persisted + empty circle; **compute — WIP**), `/api/reactions/*`, `/api/search/*`, `/api/genres/*`, `/api/directors` (+ `/{kinopoisk_id}`, `/{id}/films`) |
| **404 (срез продукта)** | `/api/watch-parties*`, `/api/films/{id}/playback` |
| **501 — в очереди** | остальные GET (~70+) |

## TDD

- Интеграционные тесты: `backend-go/tests/integration/*_test.go`, тег `integration`.
- Запуск: `make backend-go-test-integration` (схема `pytest_go_int`, bootstrap через `src/bootstrap_pytest_schema.py`).
- Если bootstrap завис на `DROP SCHEMA`: на `filmony_test` могут висеть зомби-сессии (`pg_stat_activity`); завершить их на сервере Postgres или попросить суперпользователя `pg_terminate_backend`.
- Цикл: перенос сценария из `backend/src/tests/integration/api/test_*.py` → красный тест → Go handler + `internal/<domain>` → зелёный.

## Как портировать следующий маршрут

1. Прочитать `api/.../routes.py` + `services/...` в Python.
2. Добавить sqlc-запросы / доменный пакет в `internal/<domain>/`.
3. Зарегистрировать хендлер в `internal/transport/http/api/register.go`.
4. Сверить с `backend/src/tests/integration/api/*` (те же статусы и JSON).

## Schema

`backend-go/db/schema.sql` — pg_dump с homelab (baseline для sqlc).
