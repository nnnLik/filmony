# Prod GET benchmark — makhm_ra

**Дата:** 2026-12-11  
**Пользователь:** `makhm_ra` (`profile_slug` `u83128ffb7116`)  
**Среда:** homelab, prod DB + ASGI in-process (тот же образ `filmony-backend`, без HTTP через Caddy).

## Профиль `short`

| Тип маршрута | Итераций |
|--------------|----------|
| Обычные GET | 15 |
| Тяжёлые (media, comments, search, …) | 5 |
| Супертяжёлые (`/api/feed/global`, `/api/cards/feed`, `/api/me/bootstrap`) | 3 |
| Таймаут одного запроса | 45 s |

## Данные

Полный машиночитаемый отчёт (обновляется после **каждого** эндпоинта; при обрыве остаётся частичный результат):

- [`prod-get-benchmark-makhm_ra-2026-12-11.json`](prod-get-benchmark-makhm_ra-2026-12-11.json)

Поля по каждому маршруту: `latency_ms_avg`, `latency_ms_p50`, `latency_ms_p95`, `body_bytes_avg`, `status_mode`, `container_mem_mib_avg`, `skipped` / `skip_reason`.

## Повтор / дозапуск на homelab

```bash
# скрипт: scripts/prod_benchmark_get_endpoints.py
ssh homelab 'docker exec -w /opt/app filmony-backend python /tmp/prod_benchmark_get_endpoints.py \
  --benchmark-profile short --out /tmp/get-benchmark-makhm_ra-short.json'
```

При наличии JSON с `meta.status != complete` скрипт **resume** — пропускает уже записанные `path_template`.

Статус в JSON: `meta.status` — `in_progress` | `complete`.

## Исключения

- `/api/feed/global` и `/api/feed/global/events` — **не гонялись** в ASGI (на проде зависают; в JSON `skip_reason: excluded_asgi_hang_use_http`). Имеет смысл отдельно померить через HTTP с homelab/Caddy.
- `/health/ready` на проде может отдавать 500 (validation `checks`) — смотри `status_counts` в JSON.

## Скрипт

`scripts/prod_benchmark_get_endpoints.py` — инкрементальная запись после каждого эндпоинта, **resume** при повторном запуске с тем же `--out`.