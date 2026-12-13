# Prod GET benchmark (Go HTTP)

Replaces legacy `infra/scripts/prod_benchmark_get_endpoints.py` (FastAPI ASGI in-process).

## Tooling

| Piece | Location |
|-------|----------|
| CLI | `filmony-cli benchmark get-endpoints` |
| Library | `apps/backend-go/internal/benchmark/getendpoints/` |
| Homelab helper | `infra/scripts/prod_benchmark_get_endpoints.sh` |

## Profile `short` (Python parity)

| Route weight | Iterations |
|--------------|------------|
| Default GET | 15 |
| Heavy (`/media/`, `.mp3`, `/bootstrap`, `community-cards`, `/comments`, `/search`, `/feed`, `year-recap`) | 5 |
| Super-heavy (`/api/cards/feed`, `/api/me/bootstrap`) | 3 |
| Per-request timeout | 45s |

Heavy/super-heavy lists match the Python script.

## Transport

- **Default:** HTTP against running `filmony-api` (`transport: http` in JSON).
- Base URL: `--base-url`, or `BENCHMARK_BASE_URL`, or `http://127.0.0.1:$PORT` inside the backend container.
- `/api/feed/global` is **included** (unlike ASGI runs that hung).
- `/api/feed/global/events` is **skipped** (`excluded_sse_stream`) unless you need a dedicated SSE probe.
- `--legacy-asgi-skips` reproduces Python ASGI exclusions (`excluded_asgi_hang_use_http` on global + events).

## Subject user

- `--user-profile-slug` (default `u83128ffb7116` / makhm_ra).
- Session JWT issued with `AUTH_JWT_SECRET` (same as API).
- Path parameters resolved from prod DB (cards, films, posts, digests, taste quiz, etc.).

## Output

Same JSON shape as the 2026-12-11 report:

- `meta`: status, profile, transport, `base_url`, endpoint counts, memory
- `results[]`: `latency_ms_avg/p50/p95`, `body_bytes_avg`, `status_mode`, `skipped`, `skip_reason`, …

Incremental write after **each** endpoint; **resume** when `meta.status != complete` and `--out` already exists.

## Run on homelab

```bash
# from repo
chmod +x infra/scripts/prod_benchmark_get_endpoints.sh
./infra/scripts/prod_benchmark_get_endpoints.sh

# or explicit
ssh homelab 'docker exec -i filmony-backend filmony-cli benchmark get-endpoints \
  --benchmark-profile short \
  --user-profile-slug u83128ffb7116 \
  --out /tmp/get-benchmark-makhm_ra-short.json'
```

Copy JSON locally:

```bash
scp homelab:/tmp/get-benchmark-makhm_ra-short.json docs/engineering/
```

## Compare with Python snapshot

Historical ASGI run: [`prod-get-benchmark-makhm_ra-2026-12-11.json`](prod-get-benchmark-makhm_ra-2026-12-11.json).  
New runs add `meta.base_url` and use `transport: http`; latency includes network/Caddy when `base-url` is public.