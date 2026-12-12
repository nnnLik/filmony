# Worker (Asynq)

Target queue stack: [Asynq](https://github.com/hibiken/asynq) on Redis — same role as Celery for Telegram engagement and other async jobs.

Current scaffold:

- `filmony-worker` registers a **ping** task handler for smoke tests.
- Production handlers will live under `internal/` feature packages and be wired from `cmd/filmony-worker`.

Redis URL: `REDIS_URL` (same as Python Celery broker when shared).