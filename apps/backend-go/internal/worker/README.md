# Worker (Asynq)

Фоновые задачи Filmony: [Asynq](https://github.com/hibiken/asynq) на Redis (тот же `REDIS_URL`, что у API).

- `filmony-worker` — long-running consumer.
- Handlers регистрируются из `cmd/filmony-worker` и пакетов `internal/`.
- Периодические batch/cron — также `filmony-cli` (см. `docs/engineering/prod-cron-filmony.md`).

Smoke: ping-task для health и интеграционных проверок очереди.