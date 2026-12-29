# Аудит безопасности Filmony — 2026-12-07

> **Статус:** завершён первичный аудит (SAST + ручной review + dependency audit + read-only проверка живого стенда).
> **Разрешение:** владелец приложения явно разрешил аудит, включая проверку задеплоенного стенда.
> **Репозиторий:** `github.com/nnnLik/Filmony` (публичный), commit `cc7d4e9`.
> **Живые объекты:** `https://filmony.admin-garbata.lol/` (SPA) и `https://filmony-api.admin-garbata.lol` (API, найден в бандле SPA).
> **Характер проверки:** только read-only запросы и безопасные негативные тесты (невалидный initData, форж JWT с дефолтным секретом). Аутентифицированных действий, брутфорса, записи данных и destructive-тестов не выполнялось.

Этот документ — рабочее задание для следующего агента. Каждая находка содержит: где смотреть, почему это важно, как чинить, как проверить фикс. В конце — раздел **«Что ещё не смотрено»** с приоритетами.

---

## 0. Легенда приоритетов

| Severity | Значение |
|---|---|
| **High** | Эксплуатируется удалённо / ведёт к утечке данных, компромату, отказу сервиса или захвату аккаунта. Чинить в первую очередь. |
| **Medium** | Требует дополнительных условий, но даёт реальный ущерб (CSRF, SSRF-цепочки, DoS, утечка PII, supply chain). |
| **Low** | Defense-in-depth, неверная конфигурация, ограниченный impact. |
| **Info** | Гигиена, наблюдаемость, потенциальные баги без прямой эксплуатации. |

---

## 1. Краткое резюме

Найдено:

- **3 High**: PII в публичном репозитории; SSRF через пользовательский URL постера; отсутствие лимитов на загрузки/размеры тел/SSE (DoS и выжигание хранилища).
- **10 Medium**: CSRF из-за `SameSite=None` + cookie-auth; дефолтный JWT-секрет как fail-open; отсутствие security-заголовков; 7-дневные неотзываемые токены в `sessionStorage`; публичные OpenAPI/Swagger и детальный health; внешние картинки как трекеры; неавторизованный Telegram-avatar proxy; supply chain CI/CD; live-секреты с правами 0644; приватность batch-эндпоинтов.
- **9 Low/Info**: open redirect-стойкость `returnTo`, отсутствие проверки схемы URL во фронте, iframe без sandbox, CSV-инъекции, replay-окно initData, bot token в URL, `allowedHosts: true` в dev, root-контейнер и dev-RustFS с дефолтными кредами, хрупкая проверка хоста Кинопоиска, необработанные `httpx`-ошибки.

Что **не подтвердилось** на живом стенде:

- Дефолтный JWT-секрет **не используется** в проде (форж с дефолтным секретом отклонён как `invalid session`).
- CORS настроен корректно: чужой Origin не получает `Access-Control-Allow-Origin`, preflight для разрешённого Origin корректен.
- SQL-инъекций, RCE-паттернов (`eval/exec/pickle/yaml.load/subprocess`), stored XSS в React-коде и прямых IDOR в проверенных мутирующих ручках не найдено.
- Бэкенд-зависимости (prod-группа, 49 пинов) по OSV на 2026-12-07 — 0 совпадений.
- Токен бота не найден ни в git-истории, ни в собранном фронтенд-бандле.

---

## 2. Методика и границы

### 2.1 Что делалось

1. Ручной review backend (`backend/src/**`) и frontend (`frontend/src/**`).
2. Поиск опасных паттернов: SQL-конкатенация, `text()`, `eval/exec`, `pickle`, `yaml.load`, `subprocess`, файловые пути, SSRF-источники, загрузки файлов, авторизация по `{id}`, cookie/JWT, CORS, CSV, Telegram HTML.
3. Dependency audit:
   - backend: `uv export --only-group prod` → 49 пинов → OSV `querybatch` → 0 совпадений;
   - frontend: `npm audit` (prod и полный, включая dev/build-chain);
   - сверка `package-lock.json`.
4. Живой стенд (read-only):
   - заголовки SPA и API;
   - CORS (allowed/evil Origin, preflight);
   - `/openapi.json`, `/docs/swagger`, `/health`, `/health/ready`;
   - невалидный initData → 401;
   - форж JWT дефолтным секретом с несуществующим `sub` → 401 `invalid session` (значит, дефолт не активен);
   - поиск секретов/сорсмапов в собранных JS.
5. Проверка git-гигиены: `git ls-files vars/`, история по `.env.production`, поиск токена по истории (`git log -S`).

### 2.2 Что НЕ делалось

- Не логинились в приложение (нет легитимного initData под рукой), поэтому не проверялись авторизованные сценарии, IDOR на реальных данных, CSRF-практика, лимиты под нагрузкой.
- Не проверялся Telegram-бот как сервер (его кода в репозитории нет: здесь только исходящий Bot API client и проверка initData/login widget).
- Не проверялась инфраструктура: Caddyfile, `compose.yml` на VPS, Redis/Postgres, R2 bucket policy, firewall, Cloudflare Workers.
- Не выполнялся нагрузочный/фаззинг/DAST, не проверялись race conditions.
- Не аудировались Rust/Tauri-зависимости desktop-клиента (`cargo audit`).

---

## 3. Сводная таблица

| ID | Severity | Область | Суть | Основные файлы |
|---|---|---|---|---|
| SEC-01 | **High** | Privacy / repo | Реальные PII пользователей в публичном репозитории (фикстуры и скриншоты) | `fixtures/user.sql`, `fixtures/card_comment.sql`, `fixtures/user_subscription.sql`, `docs/assets/screenshots/06-passport.png` |
| SEC-02 | **High** | SSRF | Сервер фетчит произвольный URL постера, заданный пользователем, с follow-redirects | `services/telegram/send_bot_message.py`, `send_watchlist_invite_notification.py`, `create_planned_user_card.py` |
| SEC-03 | **High** | DoS / Abuse | Нет лимитов тел запросов, квот загрузок, лимитов SSE и лимитов дорогих внешних вызовов | `api/**/routes.py`, `services/**/upload*`, `global_feed_head_broker.py` |
| SEC-04 | **High** (advisory) | Dependencies | `react-router@8.3.0` с high-уязвимостями; fixed ≥ 8.5.1 (актуально 8.5.3) | `frontend/package.json`, `frontend/package-lock.json` |
| SEC-05 | **Medium** | CSRF | `SameSite=None` + cookie-auth + мультипарт-ручки без CSRF-защиты | `api/auth/routes.py`, `deps/auth.py`, upload-ручки |
| SEC-06 | **Medium** | Auth | Дефолтный `AUTH_JWT_SECRET` в коде (fail-open при забытом env) | `conf/settings.py` |
| SEC-07 | **Medium** | Headers | Нет HSTS/CSP/nosniff/Referrer-Policy; публичные Swagger и OpenAPI | `utils/app_utils.py`, `conf/settings.py` |
| SEC-08 | **Medium** | Sessions | JWT живёт 7 дней, не отзывается, Bearer в `sessionStorage`, нет `no-store` | `issue_session_jwt.py`, `filmonySession.ts`, `api/auth/routes.py` |
| SEC-09 | **Medium** | Privacy | Произвольные внешние URL картинок → трекинг IP/UA зрителей; нет схемной валидации URL | `create_feed_post.py`, `create_user_card.py`, `FeedPostCard.tsx` |
| SEC-10 | **Medium** | DoS / PII | Публичный `/users/{id}/telegram-avatar` без auth/кэша/лимита, 3 вызова Bot API на запрос | `api/profile/users_routes.py`, `get_telegram_avatar_bytes.py` |
| SEC-11 | **Medium** | CI/CD | Actions не запинены по SHA; `ssh-keyscan || true`; авто-миграции; аудиты non-blocking; `curl \\| sh` | `.github/workflows/*`, `scripts/security-audit-backend.sh` |
| SEC-12 | **Medium** | Secrets | Live-секреты в локальном `vars/.env.production` с правами 0644; нет политики ротации | `vars/.env.production` (untracked) |
| SEC-13 | **Medium** | DoS | Неограниченное число SSE-подключений на пользователя | `services/feed/global_feed_head_broker.py`, `api/watch_parties/routes.py` |
| SEC-14 | **Low** | Privacy | Batch-ручки отдают активность/accuracy любых пользователей по UUID | `api/watch_parties/routes.py`, `api/taste_quiz/routes.py` |
| SEC-15 | **Low** | Client | `sanitizeReturnTo` пропускает `/\evil.com` | `frontend/src/lib/sanitizeReturnTo.ts` |
| SEC-16 | **Low** | Client | `openExternalUrl` без allowlist схем/хостов; iframe без sandbox | `frontend/src/lib/openExternalUrl.ts`, `FilmWatchPage.tsx` |
| SEC-17 | **Low** | CSV | CSV-экспорт без нейтрализации формул | `services/profile/export_my_user_cards_csv_telegram.py` |
| SEC-18 | **Low** | Auth | Replay initData/login-widget в окне 24 ч | `verify_telegram_init_data.py`, `verify_telegram_login_widget.py` |
| SEC-19 | **Low** | Secrets | Bot token в URL; риск утечки через traceback/логи | `integrations/telegram/bot_api_client.py` |
| SEC-20 | **Low** | Dev | `server.allowedHosts: true`; dev-RustFS с `rustfsadmin/rustfsadmin` на 0.0.0.0 | `frontend/vite.config.ts`, `docker-compose.yml` |
| SEC-21 | **Low** | Container | Прод-контейнер работает от root | `backend/Dockerfile` |
| SEC-22 | **Info** | Validation | `host.endswith('kinopoisk.ru')` вместо точного списка | `services/kinopoisk/parse_url.py` |
| SEC-23 | **Info** | Robustness | В Telegram-avatar сервисах ловятся только `OSError`, `httpx`-ошибки дают 500 | `get_telegram_avatar_bytes.py`, `resolve_telegram_avatar_url.py` |

---

## 4. Детальные находки

### SEC-01 — [High] Реальные PII в публичном репозитории

**Где:**

- `fixtures/user.sql:2-3` — две записи с реальными `telegram_user_id`, именами, username и реальными ссылками на аватар Telegram; дальше идут синтетические `fixture_*`.
- `fixtures/card_comment.sql`, `fixtures/user_card.sql`, `fixtures/user_subscription.sql`, `fixtures/user_reaction.sql`, `fixtures/feed_post.sql` — активность и связи этих реальных пользователей (комментарии, подписки, карточки).
- `docs/assets/screenshots/06-passport.png` — профиль, похожий на реальный: отображаемое имя, `@slug`, bio, счётчики. Проверить и заменить на синтетический.
- Репозиторий **публичный** (`api.github.com/repos/nnnLik/Filmony` → `"private": false`, `master`).

**Почему это важно:** это персональные данные (идентификаторы Telegram, имена, юзернеймы, фото, вкусы/оценки/комментарии) в открытом доступе. Для РФ — 152-ФЗ, для ЕС — GDPR. Даже удаление файла в новом коммите не убирает данные из истории, форков и кэшей GitHub.

**Как исправить:**

1. Немедленно заменить реальные строки в `fixtures/user.sql` и всех связанных SQL на полностью синтетические UUID/ID/имена (в репозитории уже есть схема `f000000x-...`, `91000010x` — использовать её для всех).
2. Проверить все `fixtures/*.sql` на реальные UUID/Telegram ID (они перечислены в отдельном приватном списке у владельца; в этот отчёт значения намеренно не переносятся) и заменить.
3. Почистить скриншоты: переснять на тестовом аккаунте с вымышленным именем/слагом/био.
4. Почистить git-историю:
   - `git filter-repo --replace-text replacements.txt` (или BFG) для текстовых фикстур;
   - для бинарных скриншотов — `git filter-repo --path docs/assets/screenshots/06-passport.png --invert-paths`, затем добавить уже очищенный файл;
   - force-push во все ветки/теги;
   - написать в GitHub Support запрос на purge кэшированных объектов/форков (форки не чистятся автоматически).
5. Уведомить человека, чьи данные были опубликованы (если это не тестовый аккаунт).
6. Профилактика:
   - генерировать фикстуры только из фабрики фейковых данных;
   - pre-commit/CI сканер PII (например, `gitleaks` + кастомное правило на `telegram_user_id`/`t.me/i/userpic`);
   - запретить `pg_dump` реальных таблиц в `fixtures/` (добавить в README и в pre-commit).

**Проверка после фикса:**

```bash
# значения брать из приватного списка владельца, не из этого отчёта
git grep -nE '<real-uuid-prefix>|<real-telegram-id>'
git log --all -S '<real-telegram-id>' --oneline
# должно быть пусто
```

**Важно:** этот отчёт сам не должен содержать PII/секретов. Значения выше не приводим.

---

### SEC-02 — [High] SSRF через пользовательский URL постера

**Где:**

- `backend/src/services/telegram/send_bot_message.py:51-106` — `_download_poster_bytes(url)`:
  - `httpx.AsyncClient(timeout=35.0, follow_redirects=True)`;
  - нет allowlist хостов;
  - нет блокировки private/loopback/link-local/metadata IP;
  - нет валидации финального URL после редиректов.
- `backend/src/services/telegram/send_watchlist_invite_notification.py:239-240` — источник постера:
  ```python
  poster_url = (
      film.poster_url if film is not None and film.poster_url else card.display_cover_url
  )
  ```
- `backend/src/services/cards/create_planned_user_card.py:246-248, 335-337, 379-381` — `display_cover_url` берётся из клиентского `data['poster_url'] / data['display_cover_url']` без allowlist.
- Клиентские источники:
  - `backend/src/api/profile/schemas.py:71` — `provider_meta: dict | None`;
  - `backend/src/api/watchlist/schemas.py:17` — `provider_meta: dict`;
  - запись `POST /api/me/watchlist` (`api/profile/me_routes.py:274-343`) принимает `provider_meta`.

**Цепочка эксплуатации:**

1. Атакующий создаёт `POST /api/me/watchlist` с `card_id` + `provider_meta: {"poster_url": "http://169.254.169.254/..."}`.
2. Сервис создаёт planned card, где `display_cover_url` = атакующий URL.
3. Атакующий приглашает mutual-друга (или sock puppet) на «Позже» вместе (`watch_with_user_ids`).
4. `SendWatchlistInviteNotificationService` берёт `card.display_cover_url`, вызывает `send_photo` → `_download_poster_bytes` → сервер делает GET на произвольный адрес.
5. Если внутренний ответ — картинка, она отправляется в Telegram получателю (эксфильтрация байтов). Если нет — всё равно выполняется blind SSRF (сканеры, внутренние GET-ручки, метаданные, DNS-rebinding, редиректы на private IP).

**Impact:** SSRF с произвольным GET от лица бэкенда, доступ к internal network / cloud metadata (в зависимости от инфраструктуры), возможная утечка внутренних изображений, атаки на внутренние сервисы с GET-побочками.

**Как исправить (приоритет — убрать фетч вообще):**

Вариант A (рекомендуемый): не скачивать произвольный постер на бэкенде.

- Для watchlist-invite использовать только `film.poster_url` (данные провайдера) либо наш собственный uploaded cover под `/api/cards/media/user_media/user_card_covers/...`.
- Если нужен внешний URL — отдавать его Telegram в `sendPhoto` (Telegram сам сходит по URL, наш периметр не участвует) или проксировать через отдельный allowlisted image-proxy.
- Для `provider_meta.poster_url` вообще не принимать внешние URL: разрешить только `/api/cards/media/...` (проверять `is_safe_user_card_media_key`) либо `https://image.tmdb.org/...`, `https://avatars.mds.yandex.net/...` и т.п.

Вариант B (если фетч нужен):

```python
# backend/src/utils/outbound_url.py
import asyncio
import ipaddress
import socket
from urllib.parse import urlparse

ALLOWED_POSTER_HOSTS = {
    'image.tmdb.org',
    'avatars.mds.yandex.net',
    'kinopoiskapiunofficial.tech',
}

async def assert_safe_outbound_url(url: str, allowed_hosts: set[str]) -> None:
    p = urlparse(url)
    if p.scheme not in {'http', 'https'} or not p.hostname:
        raise ValueError('invalid url')
    if p.hostname.lower() not in allowed_hosts:
        raise ValueError('host not allowed')
    infos = await asyncio.get_running_loop().getaddrinfo(
        p.hostname, p.port or 443, type=socket.SOCK_STREAM
    )
    for info in infos:
        ip = ipaddress.ip_address(info[4][0])
        if (
            ip.is_private or ip.is_loopback or ip.is_link_local
            or ip.is_reserved or ip.is_multicast or ip.is_unspecified
        ):
            raise ValueError('private address blocked')
```

Дополнительно в `_download_poster_bytes`:

- `follow_redirects=False`;
- ручной цикл максимум 1–2 редиректа, на каждом шаге `assert_safe_outbound_url`;
- `trust_env=False` (не тащить системные прокси);
- ограничение по размеру уже есть (10 MB), сохранить;
- проверять `Content-Type`/магию (уже есть);
- таймаут и запрет нестандартных портов (оставить только 443/80);
- логировать host только после валидации.

**Проверка фикса:**

- Юнит-тесты на `assert_safe_outbound_url`: private IP, loopback, `169.254.169.254`, DNS rebinding (mock `getaddrinfo`), redirect на private.
- В staging: `provider_meta.poster_url` на canary `http://127.0.0.1:<port>` и на внутренний canary — убедиться, что запрос не уходит и приходит 400.
- E2E: обычный постер из TMDB/Kinopoisk всё ещё отправляется.

---

### SEC-03 — [High] Отсутствие лимитов: body size, квоты загрузок, SSE, дорогие вызовы

Это зонтичная находка; ниже подпункты, каждый можно чинить отдельно.

#### 3a. Нет лимита размера тела запроса на edge

**Где:**

- FastAPI/Starlette не имеют глобального лимита; `UploadFile = File(...)` заставляет Starlette **полностью распарсить multipart до входа в обработчик** (файл спулится на диск), поэтому проверка `_read_upload_body_max` уже после парсинга.
- Ручки:
  - `POST /api/profile/avatar` — `api/profile/me_routes.py:219-244`;
  - `POST /api/cards/{card_id}/audio` — `api/cards/routes.py:538-570` (50 MB);
  - `POST /api/cards/covers/upload` — `api/cards/routes.py:331-355`;
  - `POST /api/cards/comment-images/upload` — `api/cards/routes.py:303-328`;
  - `POST /api/feed-posts/upload` — `api/feed_posts/routes.py:199-219`.
- JSON-ручки:
  - `POST /api/auth/telegram` — `init_data` без `max_length` (`api/auth/schemas.py:4-11`);
  - `POST /api/auth/telegram-widget` — `hash`/`photo_url`/поля без лимитов (`api/auth/schemas.py:13-21`);
  - `provider_meta: dict` без лимита размера;
  - `watch_note: str` без верхней границы (`api/profile/schemas.py:75`, `api/cards/schemas.py:40`);
  - `FeedPostUpdateRequest.body` без `max_length` (`api/feed_posts/schemas.py:74-76`).

**Impact:** отправка гигабайтных multipart/JSON тел (спул на диск, память, CPU на HMAC/парсинг), disk exhaustion, OOM, замедление всех запросов. Без edge-лимита защита в обработчике не помогает от самого факта парсинга.

**Fix:**

1. На Caddy (или другом edge):
   ```caddyfile
   request_body {
       max_size 6MB
   }
   # отдельный matcher/route для аудио, например 52MB, и лимит только для авторизованных
   ```
   Проверить, что Caddy-конфиг в репозитории/на VPS реально содержит лимиты.
2. В Pydantic — явные `max_length`:
   ```python
   init_data: str = Field(..., max_length=8192)
   hash: str = Field(..., max_length=128)
   photo_url: str | None = Field(default=None, max_length=2048)
   watch_note: str = Field(default='', max_length=2000)
   guesser_user_ids: list[UUID] = Field(default_factory=list, max_length=100)
   ```
   Для `provider_meta` — `field_validator`, ограничивающий `len(orjson.dumps(value))` (например, 8 KB) и глубину/ключи.
3. Добавить `Content-Length` проверку middleware до парсинга (для не-chunked), но полагаться на edge.

#### 3b. Нет квот на загрузки (storage abuse)

**Где:**

- `services/cards/upload_user_card_audio.py:22` — 50 MB на файл, без квоты;
- `services/feed_posts/upload_feed_post_image.py:17` — 5 MB (используется для постов, комментариев и обложек);
- `utils/avatar_photo_url.py:8` — 5 MB.

**Impact:** любой пользователь может залить десятки гигабайт в R2 (деньги/квота), забить БД метаданными, использовать приложение как бесплатный хостинг и как SSRF-полигон из SEC-02.

**Fix:**

- Лимит на пользователя: количество объектов + суммарные байты (Redis counter или отдельная таблица `user_storage_usage`);
- дневной rate limit на upload-ручки (например, 50 изображений/день, 5 аудио/день);
- TTL/cleanup для orphan-объектов, которые не привязаны к карточке/посту (`DeleteStored...` уже есть для аудио — распространить на обложки/комментарии);
- проверять `content_type` + магию для изображений (сейчас для cover/feed sniff нет, см. SEC-09/17);
- запретить загрузку на чужие `card_id` (сейчас ownership есть — ок, но CSRF обходит, см. SEC-05).

#### 3c. Неограниченный `guesser_user_ids` → тяжёлый SQL `IN`

**Где:** `backend/src/api/taste_quiz/schemas.py:90-93` (`TasteQuizKnowledgeBatchRequest`), `services/taste_quiz/batch_knowledge.py:31-53` (`...in_(unique_ids)`).
Для сравнения `TasteQuizKnowledgeBatchAsGuesserRequest` уже имеет `max_length=100` (`schemas.py:95-98`).

**Impact:** авторизованный пользователь отправляет, например, 1 000 000 UUID → гигантский SQL-параметр/память/500/латентность.

**Fix:** `guesser_user_ids: list[UUID] = Field(default_factory=list, max_length=100)` + дедуп/лимит в сервисе.

#### 3d. Неограниченные `provider_meta` и `watch_note`

**Где:** `WatchlistEntry.provider_meta` — `JSON` (`models/watchlist_entry.py:22`), `UserCard.watch_note` — `Text` (`models/user_card.py:81-86`), `WatchlistEntry.watch_note` валидируется без верхней границы (`services/watchlist/create_watchlist_entry.py:47-60`).

**Impact:** запись мегабайтных JSON/текста → раздувание БД, ответы API, captions (там обрезка, но не всегда), память.

**Fix:** лимит 2–8 KB на `watch_note`, 8–16 KB на `provider_meta`, валидация структуры (только известные поля, без вложенности).

#### 3e. Неограниченные SSE-подключения

**Где:**

- `services/feed/global_feed_head_broker.py:39-63` — каждая подписка = `asyncio.Queue` + вечный generator;
- `api/feed/routes.py:95-103` — `GET /api/feed/global/events`;
- `api/watch_parties/routes.py:508+` — `GET /api/watch-parties/{id}/events` (SSE).

**Impact:** один авторизованный пользователь открывает тысячи SSE → память/FD/Redis-подключения, worker исчерпан; для watch party — ещё и Redis pub/sub каналы.

**Fix:**

- per-user/IP лимит (`MAX_SSE_PER_USER = 2`) через Redis `INCR` + TTL, `DECR` в `finally`;
- глобальный `asyncio.Semaphore` на воркер;
- таймаут простоя (например, 10 минут без событий — закрыть, клиент переподключится);
- edge connection limits.

#### 3f. Нет rate limit на дорогие/внешние вызовы

**Где:**

- `GET /api/users/{user_id}/telegram-avatar` — 3 вызова Telegram Bot API (`services/profile/get_telegram_avatar_bytes.py:48-79`);
- `GET /api/catalog/search` и `/api/catalog/candidates` — Kinopoisk/RAWG (`api/catalog/routes.py:280-369`); `q` без `max_length` в `/candidates`;
- `POST /api/catalog/resolve-by-url` — YouTube oEmbed/Kinopoisk;
- `GET /api/films/{id}/playback` — внешний pleer.video;
- `POST /api/me/cards/export-csv`, `POST /api/notifications/ping` — Telegram sendDocument/sendMessage.

**Impact:** выжигание квот платных API, Telegram rate limit (тогда страдают уведомления всех), CPU/сеть, каскадные 429.

**Fix:**

- Redis token bucket per user + per IP для этих ручек;
- кэширование `telegram-avatar` (в RustFS + ETag) и каталога (уже частично есть);
- `q` max_length (например, 128) для `/candidates` и `/search` (в `/search` уже 128);
- глобальный лимит исходящих вызовов к Telegram (concurrency semaphore).

**Проверка:** нагрузочный тест staging: 100 параллельных запросов к avatar/search/SSE → 429/503, память стабильна, БД не падает.

---

### SEC-04 — [High advisory, Medium actual] Уязвимый `react-router@8.3.0`

**Где:** `frontend/package.json:24` (`"react-router": "^8.3.0"`), `frontend/package-lock.json` → `node_modules/react-router: 8.3.0`.

**npm audit (prod):**

```
react-router 8.0.0 - 8.5.0  severity: high (direct)
- GHSA-2rq8-3rm6-2w8f  Unauthenticated DoS via unbounded route-manifest path expansion (SSR)
- GHSA-qhgm-jj2j-75wj  Prototype Pollution via vendored turbo-stream deserializer
- GHSA-mjj8-rxh9-q8f5  XSS via escapeHtml in meta refresh (SSR)
- GHSA-7m2v-44vx-v55w  Open redirect via tab character in redirect()
- GHSA-x8j4-g9rr-8j87  Polynomial-time ReDoS in matchPath/matchRoutes
- GHSA-8wpx-2pj4-ggvx  Cross-scheme CSRF bypass in Origin validation
fixed in >= 8.5.1 (latest 8.5.3)
```

**Применимость:** приложение — SPA на declarative `<Routes>` (`frontend/src/routes.tsx`), SSR/turbo-stream/RSC не используются; наиболее релевантны ReDoS (`matchPath`) и open redirect. Тем не менее обновление тривиально и обязательно.

**Fix:**

```bash
cd frontend
npm install react-router@^8.5.3
npm audit --omit=dev
npm ci && npm run lint && npm run build && npm test
```

**Dev/build-chain (не рантайм, но чинить):**

- `@cloudflare/vite-plugin`, `wrangler`, `miniflare`, `ws` — advisory `GHSA-37g9-w4hg-h9qr` (ws < 8.23.0) и др.
- `cross-spawn` 7.1.0 — critical, **Windows-only** команды dev-инструментов (`GHSA-ghv9-86vm-4v8m`, `GHSA-m6qr-m48x-3xhh`, `GHSA-w3gc-668g-rf8f`).
- `minimatch` 11.0.9 — low (`GHSA-3924-r96c-gp9w`).

```bash
cd frontend
npm audit            # полный, с dev
npm audit fix        # после проверки changelog
npm update wrangler @cloudflare/vite-plugin
npm audit --omit=dev
```

Если `npm audit fix` не закрывает `wrangler` (на 2026-12-07 последняя 4.169.0 в аудите), поднять до первой версии вне диапазона (проверить `npm view wrangler versions`), либо временно принять как dev-only риск с записью в риск-реестре.

---

### SEC-05 — [Medium] CSRF: `SameSite=None` + cookie-auth + multipart-ручки

**Где:**

- `backend/src/api/auth/routes.py:23-36`:
  ```python
  def _session_cookie_samesite() -> str:
      return 'none' if settings.app.is_prod else 'lax'
  ...
  response.set_cookie(..., httponly=True, secure=settings.app.is_prod, samesite=..., path='/')
  ```
- `backend/src/deps/auth.py:16-40` и `46-67` — токен берётся из Bearer **или из cookie**.
- Мутирующие multipart-ручки (перечислены в SEC-03a) принимают cookie-auth; `application/json`-ручки защищены preflight, а `multipart/form-data` — «simple request», preflight не делает.

**Почему это работает:** прод-фронт и API — один site (`*.admin-garbata.lol`) но **разные origin**, поэтому в проде включили `SameSite=None`. Это разрешает браузеру отправлять cookie и на кросс-сайтовые запросы. Атакующий со своего сайта делает:
```html
<form action="https://filmony-api.../api/cards/123/audio" method="POST" enctype="multipart/form-data">
  <input type="file" name="file">
</form>
<script>document.forms[0].submit()</script>
```
Жертва отправляет свой файл на **свою же** карточку (id публичный) — контент-дефейс, либо `POST /api/profile/avatar` — подмена аватара, либо заливка файлов в R2 (SEC-03b).

**Impact:** действия от имени жертвы: подмена аватара, прикрепление аудио к её карточкам, загрузка файлов; logout-CSRF. Без чтения ответа, но запись реальная.

**Fix (сделать всё):**

1. `samesite='lax'` в проде. Фронт и API — same-site (subdomains одного eTLD+1), поэтому cookie будет отправляться при XHR/fetch. Если Tauri/desktop требует cross-site cookie — использовать Bearer, а не cookie, или `Partitioned` (CHIPS).
2. Запретить cookie-only auth для небезопасных методов:
   ```python
   # deps/auth.py
   async def get_current_user(request: Request, ...):
       bearer = ...
       cookie = ...
       if bearer: token = bearer
       elif cookie and request.method in {'GET', 'HEAD', 'OPTIONS'}:
           token = cookie
       elif cookie:
           # разрешить только с валидным Origin/Referer и CSRF-заголовком
           ...
   ```
   Практичнее: вынести в отдельную зависимость `CookieSessionOnlyRead` / `MutationAuth` и применить к POST/PATCH/DELETE.
3. Двойная защита: Origin/Referer check для всех небезопасных запросов с cookie:
   ```python
   origin = request.headers.get('origin')
   if origin is not None and origin not in settings.app.CORS_ALLOW_ORIGINS:
       raise HTTPException(403, 'csrf origin rejected')
   ```
   Плюс `Sec-Fetch-Site` (`cross-site` → reject).
4. Добавить CSRF double-submit token для браузерной (cookie) ветки: cookie `csrf` (не HttpOnly) + header `X-CSRF-Token`; фронт уже читает cookie? Нет — тогда выдать токен в `/api/me/profile` и слать header.
5. Тест: локальный HTML PoC на staging (multipart avatar/audio) → до фикса 200/201, после — 403/401. Убедиться, что обычный TMA/браузер flow работает.

**Связанные ручки:** все из SEC-03a + `POST /api/auth/logout` (низкий), `PATCH /api/me/profile` (JSON — preflight, но Origin check всё равно полезен).

---

### SEC-06 — [Medium] Дефолтный JWT-секрет (fail-open)

**Где:** `backend/src/conf/settings.py:79-83`:
```python
class AuthJwtSettings(BaseSettings):
    jwt_secret: str = Field('development-only-change-me-32chars!!', alias='AUTH_JWT_SECRET')
```

**Impact:** если в проде/стейдже забыли `AUTH_JWT_SECRET`, любой может подписать JWT `HS256` дефолтным секретом и стать любым пользователем, зная только его UUID (`sub`). UUID пользователей видны в API/фиде.

**Проверка на живом стенде (выполнена, безопасно):** токен с `sub = random UUID`, подписанный дефолтным секретом, отправлен в `GET /api/me`; ответ `401 {"detail":"invalid session"}` → дефолт **не активен**. Это хорошая новость, но код остаётся fail-open для будущих деплоев.

**Fix:**

```python
class AuthJwtSettings(BaseSettings):
    jwt_secret: str = Field(..., alias='AUTH_JWT_SECRET', min_length=32)
```
и в `Settings.build()` / старте приложения:
```python
if settings.app.is_prod:
    if settings.auth_jwt.jwt_secret.startswith('development-only'):
        raise RuntimeError('AUTH_JWT_SECRET must be set in production')
    if len(settings.auth_jwt.jwt_secret) < 32:
        raise RuntimeError('AUTH_JWT_SECRET is too short')
```
Дополнительно: `iss`/`aud` в JWT, проверка `exp` (уже есть), `nbf`, ротация ключей через `kid` + список ключей, `AUTH_JWT_SECRET_PREVIOUS` для плавной ротации.

**Проверка:** тест `test_prod_requires_non_default_jwt_secret`; staging — форж отклоняется; валидный логин работает.

---

### SEC-07 — [Medium] Нет security-заголовков; публичные Swagger/OpenAPI и health

**Где:**

- `backend/src/utils/app_utils.py:29-38` — только CORS, никаких заголовков.
- `backend/src/conf/settings.py:50-56` — `openapi_url: '/openapi.json'`, `docs_url: '/docs/swagger'` всегда.
- Живая проверка:
  - SPA `https://filmony.admin-garbata.lol/` — заголовки: `content-type`, `etag`, `server: Caddy`, `vary`; **нет** `Strict-Transport-Security`, `Content-Security-Policy`, `X-Content-Type-Options`, `Referrer-Policy`, `X-Frame-Options`.
  - API `https://filmony-api.../health` — `server: uvicorn`, нет security-заголовков.
  - `GET /openapi.json` → 200, 135 путей, 261 KB; `GET /docs/swagger` → 200.
  - `GET /health/ready` → `{"status":"ok","checks":{"postgres":{"status":"ok"},"redis":{"status":"ok"}}}`.

**Impact:**

- Отсутствие CSP/nosniff/HSTS — нет защиты при будущем XSS/MITM, MIME-sniffing на media-прокси (см. SEC-09), downgrade.
- Публичный OpenAPI — карта всех 135 эндпоинтов и схем; облегчает атаку.
- Health раскрывает состав инфраструктуры.

**Fix:**

1. Caddy (для SPA и API):
   ```caddyfile
   header {
       Strict-Transport-Security "max-age=31536000; includeSubDomains"
       X-Content-Type-Options "nosniff"
       Referrer-Policy "strict-origin-when-cross-origin"
       Permissions-Policy "camera=(), microphone=(), geolocation=()"
       -Server
   }
   ```
2. CSP для SPA — сначала `Content-Security-Policy-Report-Only`, затем enforce. Учесть Telegram (`telegram.org` script), API origin, media, pleer.video iframe:
   ```
   default-src 'self';
   script-src 'self' https://telegram.org;
   style-src 'self' 'unsafe-inline';
   img-src 'self' data: https:;
   connect-src 'self' https://filmony-api.<domain>;
   frame-src https://pleer.video https://*.pleer.video;
   base-uri 'none'; object-src 'none'; form-action 'self';
   ```
   `frame-ancestors` не ставить `'none'`, пока не проверено, как Telegram WebView встраивает страницу (обычно это webview, не iframe, но проверить на iOS/Android).
3. `nosniff` обязательно на media-прокси (`api/cards/routes.py`, `api/feed_posts/routes.py`, `api/reactions/routes.py`, `api/profile/users_routes.py`).
4. Отключить docs в prod:
   ```python
   @property
   def openapi_config(self):
       if self.is_prod:
           return {'openapi_url': None, 'docs_url': None, 'redoc_url': None}
       ...
   ```
   Либо закрыть Basic/IP allowlist.
5. `/health/ready` в prod — только `{"status": "ok"}` (или закрыть внутренней сетью); детали (`checks`) — на internal port/healthcheck.
6. Убрать `server: uvicorn` на edge (`header -Server`), меньше fingerprinting.

**Проверка:** `curl -sI` на оба домена; `curl /openapi.json` → 404; `curl /docs/swagger` → 404; CSP не ломает TMA на iOS/Android/Desktop.

---

### SEC-08 — [Medium] Сессии: 7 дней, нет отзыва, Bearer в `sessionStorage`

**Где:**

- `backend/src/conf/settings.py:81-82` — `session_max_age_seconds=604800` (7 дней).
- `backend/src/services/auth/issue_session_jwt.py` — только `sub/typ/iat/exp`, без `jti`, без `iss/aud`.
- `backend/src/services/auth/decode_session_jwt.py` — проверка подписи/типа/exp, без отзыва.
- `backend/src/api/auth/routes.py:62-65` — `access_token` возвращается в JSON **и** ставится в HttpOnly cookie.
- `frontend/src/lib/filmonySession.ts:3-18` — Bearer в `sessionStorage`.
- `backend/src/api/auth/routes.py:49-95` — нет `Cache-Control: no-store`.

**Impact:** утечка Bearer (XSS, расширение, devtools, лог) даёт 7 дней доступа без возможности отозвать; logout чистит cookie/клиент, но сервер токен не инвалидирует. `sessionStorage` доступен JS; при отсутствии CSP (SEC-07) любой XSS = захват на неделю.

**Fix:**

- Сократить access TTL до 1–24 ч, добавить refresh (ротация refresh, reuse detection), либо server-side sessions для cookie-ветки.
- `jti` + Redis denylist/`sessions` таблица: logout и «выйти на всех устройствах» инвалидируют; при смене sensitive-полей — revoke all.
- Не возвращать `access_token` в теле, если клиент может жить на HttpOnly cookie; для desktop/Tauri — отдельный flow с коротким TTL.
- `Cache-Control: no-store` + `Pragma: no-cache` на `/api/auth/*`.
- Cookie: префикс `__Host-` (требует `Secure`, `Path=/`, без `Domain`), `SameSite=Lax` (см. SEC-05).
- Bearer хранить в памяти (React state) + silent refresh; `sessionStorage` — только fallback.

**Проверка:** `logout` → старый Bearer получает 401; TTL; cookie-атрибуты в `Set-Cookie` (можно увидеть только после логина — тест на staging).

---

### SEC-09 — [Medium] Внешние картинки как трекеры + отсутствие схемной валидации URL

**Где:**

- `backend/src/api/feed_posts/schemas.py:17` — `image_url: str | None = Field(default=None, max_length=2048)`.
- `backend/src/services/feed_posts/create_feed_post.py:51-58` — `_normalize_image_url` только trim/len, **без** проверки префикса/хоста (в отличие от комментариев к карточкам — `services/cards/user_card_comment_image_url.py`).
- `frontend/src/components/feed/FeedPostCard.tsx:74-78` — любая `http(s)` URL подставляется в `<img src>`.
- `backend/src/api/cards/schemas.py:31-33` — `display_cover_url`/`source_url` без схемной валидации.
- `backend/src/services/cards/create_user_card.py:174-184` — `_normalize_optional_url` принимает любую строку (включая `javascript:`/`data:`), только длина.
- `backend/src/services/cards/create_planned_user_card.py:246-248` — `provider_meta.poster_url` тоже без валидации.

**Impact:**

- Tracking web bug: зритель загружает `<img>` с сервера атакующего → утекают IP, UA, Referer, время просмотра; можно деанонимизировать.
- `display_cover_url` может подменить постер в чужой ленте (контент-спуфинг).
- `source_url: javascript:` сейчас не рендерится как ссылка, но это мина на будущее (если попадёт в `<a href>`/`openLink`).
- Hotlinking/abuse чужого трафика.

**Fix:**

1. Сервер: принимать `image_url`/`display_cover_url`/`poster_url`/`source_url` только:
   - либо относительный путь нашего media-прокси (`/api/feed-posts/media/user_media/...` / `/api/cards/media/...`), проверенный существующими safe-key функциями;
   - либо абсолютный `http(s)` из allowlist доменов (`image.tmdb.org`, `avatars.mds.yandex.net`, `kinopoiskapiunofficial.tech`, `img.youtube.com`);
   - отклонять `data:`, `javascript:`, `file:`, `ftp:`, protocol-relative `//` (или нормализовать).
2. Для `source_url` — строгая схема `http(s)` + allowlist хостов (kinopoisk.ru, youtube.com).
3. Frontend: `referrerPolicy="no-referrer"` на `<img>`; `loading="lazy"` уже есть; для внешних картинок — прокси через бэкенд с кэшем и SSRF-защитой.
4. В идеале — вообще убрать внешние URL из пользовательских данных: только uploaded media.

**Проверка:** попытка создать пост/карточку с `javascript:`/`data:`/`http://169.254...` → 422; обычные TMDB/Kinopoisk картинки работают.

---

### SEC-10 — [Medium] Публичный Telegram-avatar proxy

**Где:**

- `backend/src/api/profile/users_routes.py:140-156` — `GET /api/users/{user_id}/telegram-avatar` **без `CurrentUser`**.
- `backend/src/services/profile/get_telegram_avatar_bytes.py:48-79` — 3 внешних вызова Bot API (`getUserProfilePhotos`, `getFile`, `download_file`), без кэша, без ETag, без rate limit.
- `backend/src/services/profile/resolve_telegram_avatar_url.py` — тот же паттерн для резолва URL.

**Impact:**

- Любой, кто знает UUID пользователя (UUID есть в публичных профилях/фиде), может тянуть аватар.
- Каждый запрос = 3 запроса к Telegram Bot API → rate limit Telegram (бот начнёт тормозить/ошибаться во всех уведомлениях), CPU/сеть.
- Нет кэша → повторяемость.

**Fix:**

- Требовать авторизацию (или подписанный URL с коротким TTL), либо кэшировать аватар в RustFS и отдавать публично уже наш объект с `ETag`/`Cache-Control`.
- Rate limit per IP/user.
- Ограничить частоту обновления (`last_fetched_at` в БД, TTL 24 ч).
- Поймать `httpx.HTTPError` (см. SEC-23), вернуть 404/502 вместо 500.

**Проверка:** без токена — 401 (если решено закрыть); с токеном — 200 + ETag; повторный запрос — из кэша; лимит — 429.

---

### SEC-11 — [Medium] CI/CD supply chain и неблокирующие аудиты

**Где:**

- `.github/workflows/deploy.yml`:
  - actions по тегам, не по SHA (`checkout@v6`, `setup-buildx-action@v4`, `login-action@v4`, `build-push-action@v7`, `setup-node@v5`, `appleboy/ssh-action@v1`);
  - `ssh-keyscan -p "$PORT" "$SERVER_HOST" >> ~/.ssh/known_hosts 2>/dev/null || true` (строка 96) — MITM на первом подключении возможен; `StrictHostKeyChecking=accept-new` (97);
  - деплой автоматически гоняет `alembic upgrade head` (116);
  - нет `permissions:` у deploy-job (наследует дефолтные, возможно write-all);
  - `GITHUB_TOKEN` экспортируется в shell, но передаётся через stdin — ок; `secrets.GHCR_TOKEN || github.token` — ок.
- `.github/workflows/ci-backend.yml:14-44` и `ci-frontend.yml:14-46` — `continue-on-error: true`, аудит всегда завершается `exit 0`.
- `.pre-commit-config.yaml` — security-хуки тоже всегда exit 0.
- `scripts/security-audit-backend.sh:15-18` — если локальный `uv` не умеет `audit`, скрипт делает `curl -LsSf https://astral.sh/uv/install.sh | sh` без проверки подписи/чексуммы. Это исполнение кода из сети в dev/CI.

**Impact:** компрометация action/установщика = выполнение кода в CI с секретами (SSH-ключ деплоя, GHCR token); MITM SSH; известные CVE не блокируют мерж; миграция на прод запускается автоматически из CI без ручного подтверждения.

**Fix:**

1. Запинить все actions по commit SHA + Dependabot для actions.
2. `permissions:` минимальные для каждого job (`contents: read`, `packages: write` только build, `contents: write` только release).
3. Убрать `ssh-keyscan || true`; хранить `known_hosts` как secret/артефакт, проверять fingerprint; `StrictHostKeyChecking=yes`.
4. Вынести миграции в отдельный job с `environment: production` и required reviewers, не запускать автоматически после деплоя.
5. Аудиты сделать блокирующими для runtime-зависимостей: `npm audit --omit=dev --audit-level=high`, `uv audit` (uv ≥ 0.13.10) / `pip-audit`; dev-only — предупреждения.
6. Убрать `curl | sh`; использовать `astral-sh/setup-uv` с пином версии или скачивание с проверкой SHA256.
7. Добавить `gitleaks`/`trufflehog` в CI и pre-commit, SBOM (CycloneDX), `cargo audit` для desktop.
8. Проверить, что секреты не попадают в артефакты/логи (GitHub masks, но echo переменных запрещён).

**Проверка:** PR с заведомо уязвимой зависимостью должен падать в CI; deploy требует approval; `known_hosts` mismatch → fail closed.

---

### SEC-12 — [Medium] Гигиена live-секретов

**Где:**

- `vars/.env.production` существует в рабочем дереве и содержит реальные значения: `TG_APP_TOKEN`, `AUTH_JWT_SECRET`, `KINOPOISK_API_KEY`, `RUSTFS_ACCESS_KEY`, `RUSTFS_SECRET_KEY`, `DATABASE_URL` (значения здесь не приводим).
- Права файла: `-rw-r--r--` (0644) — читаемо другими пользователями машины; `.env.development.local` тоже 0644.
- Проверено:
  - `git ls-files vars/` → только `.env.development` и `.env.example`;
  - `git log --all -- vars/.env.production` → пусто;
  - поиск значения bot token по всей истории (`git log -S`) → пусто;
  - в собранном `index-*.js` токена нет.
- То есть секреты **не в git**, но лежат рядом с кодом и имеют слабые права.

**Impact:** при компрометации машины/бэкапа/архива — захват бота, forge сессий, доступ к R2 и Kinopoisk. JWT-секрет = полный захват аккаунтов (см. SEC-06).

**Fix:**

1. `chmod 600 vars/.env.production vars/.env.development.local`; `chmod 700 vars`.
2. Перенести секреты в менеджер (1Password/Vault/Doppler/SOPS), на сервере — Docker secrets / env из vault; в репозитории — только `.env.example`.
3. Ротация: bot token (BotFather `/revoke`), JWT secret (с поддержкой previous ключа), Kinopoisk key, R2 keys; после ротации обновить все окружения.
4. Если файл когда-либо попадал в zip/бэкап/чат/CI-артефакт — считать скомпрометированным и ротировать.
5. Добавить startup fail-fast: в prod пустые/дефолтные секреты → отказ старта (JWT, Telegram, DB, R2).
6. Добавить `gitleaks` в pre-commit/CI (см. SEC-11).

---

### SEC-13 — [Medium] Неограниченные SSE-подключения

См. SEC-03e. Отдельно вынесено, чтобы не потерялось: это самостоятельный вектор DoS, который не закрывается body-лимитами.

**Fix:** Redis-счётчик per user/IP + `try/finally`, лимит 2 на пользователя, таймаут простоя, edge connection limits.

---

### SEC-14 — [Low] Приватность batch-эндпоинтов

**Где:**

- `POST /api/watch-parties/watching/batch` (`api/watch_parties/routes.py:126-142`) — любой авторизованный по списку UUID получает, что смотрит пользователь и `party_id`.
- `POST /api/taste-quiz/knowledge/batch` (`api/taste_quiz/routes.py:259-270`) — owner + guessers → `attempts/accuracy/points` любой пары.
- `POST /api/taste-quiz/knowledge/batch-as-guesser` — то же, но по owner ids.

**Impact:** профилирование пользователей, утечка социальных связей/вкусов, возможность собрать граф «кто с кем играл».

**Fix:** ограничить взаимными подписками/отношением (как `AssertMutualWatchPartnerService`), либо отдавать только агрегаты по своим данным; добавить `max_length` (см. SEC-03c).

---

### SEC-15 — [Low] `sanitizeReturnTo` пропускает backslash

**Где:** `frontend/src/lib/sanitizeReturnTo.ts:1-10`:
```ts
if (!raw.startsWith('/') || raw.startsWith('//')) return '/'
return raw
```
`new URL('/\\evil.com', 'https://app')` → `https://evil.com/` (проверено в Node). React Router `pushState` на cross-origin URL обычно кидает `SecurityError`, поэтому это скорее DoS/сломанный редирект, чем рабочий open redirect, но защиту надо сделать корректной.

**Fix:**
```ts
const url = new URL(raw, window.location.origin)
if (url.origin !== window.location.origin) return '/'
if (/[\\\u0000-\u001f]/.test(raw)) return '/'
return `${url.pathname}${url.search}${url.hash}`
```
Добавить unit-тесты: `//evil`, `/\evil`, `https://evil`, `%5C`, control chars.

---

### SEC-16 — [Low] `openExternalUrl` без проверки схемы/хоста; iframe без sandbox

**Где:**

- `frontend/src/lib/openExternalUrl.ts:1-9` — `wa.openLink(url)` / `window.open(url, ...)` без проверки `http(s)`. Сейчас вызывается с `kinopoiskTitleUrl`, `trailer_youtube_url`, `filmWatchAbsoluteUrl` (внутренние/провайдерские), но `source_url` уже принимается бэкендом без схемы — мина.
- `frontend/src/pages/FilmWatchPage.tsx:722-728` — `<iframe src={iframeUrl}>` без `sandbox`; `iframeUrl` приходит из `playback_iframe_url` (pleer.video/watch party). Если провайдер скомпрометирован/подменит URL — iframe может делать top-navigation/popups.

**Fix:**

- `openExternalUrl`: `const u = new URL(url); if (u.protocol !== 'https:' && u.protocol !== 'http:') return;` + allowlist хостов для source/trailer.
- `iframe`: `sandbox="allow-scripts allow-same-origin allow-forms allow-popups allow-presentation"` (проверить, что плеер работает), либо host allowlist на бэкенде (`PleerVideoFilmDTO` — уже `http(s)`, но не host; добавить `pleer.video`/`*.pleer.video`).
- CSP `frame-src` (SEC-07) дополнительно ограничит.

---

### SEC-17 — [Low] CSV formula injection

**Где:** `backend/src/services/profile/export_my_user_cards_csv_telegram.py:28-33` — `csv.writer` экранирует разделители, но не формулы. Поля `title/tags/watch_note` — пользовательские.

**Impact:** при открытии CSV в Excel/LibreOffice ячейки, начинающиеся с `=`, `+`, `-`, `@`, могут выполнить формулы (DDE/hyperlink). Экспорт отправляется самому пользователю, поэтому impact низкий, но фикс дешёвый.

**Fix:** перед записью:
```python
def _csv_safe(value: str) -> str:
    s = str(value)
    return "'" + s if s[:1] in {'=', '+', '-', '@', '\t', '\r'} else s
```
Плюс тест.

---

### SEC-18 — [Low] Replay initData/login-widget в окне 24 ч

**Где:**

- `services/auth/verify_telegram_init_data.py:17, 39-41` — `max_age_seconds = 86400`.
- `services/auth/verify_telegram_login_widget.py:14, 34-36` — то же.

**Impact:** украденный initData/widget-payload можно переиспользовать сутки для входа. Telegram рекомендует проверять `auth_date`; 24 ч — слишком щедро, плюс нет одноразовости.

**Fix:** сократить окно до 5–15 минут для входа; кэшировать `query_id`/`hash` в Redis на окно действия и отклонять повтор; для login widget — одноразовый nonce (если Telegram его даёт) или кэш `id:auth_date:hash`.

---

### SEC-19 — [Low] Bot token в URL и риск утечки в логи/traceback

**Где:** `integrations/telegram/bot_api_client.py:44,60,77,98,111,115,123` — токен в path URL. `httpx`-исключения могут содержать request URL; в `SendTelegramBotMessageService` исключения оборачиваются и логируются (`send_bot_message.py:178-179, 204-205, 221-222, 245-246`), а часть сервисов логирует `exc` (`notify_shared_user_card.py:183-188`). Если включить Sentry/structlog с request URL — токен утечёт.

**Fix:**

- Добавить logging-фильтр, редактирующий `bot\d+:[\w-]+` → `bot<redacted>` во всех логах/exception messages.
- Не логировать `exc` целиком для сетевых ошибок; логировать `type(exc).__name__` и безопасные поля.
- В Sentry — `send_default_pii=False`, `before_send` со скраббингом URL.
- По возможности использовать локальный Bot API server/прокси, чтобы токен не был в path (опционально).

---

### SEC-20 — [Low] Dev-конфигурация: `allowedHosts: true` и RustFS admin

**Где:**

- `frontend/vite.config.ts:57` — `server.allowedHosts: true` (DNS rebinding на dev-сервер).
- `docker-compose.yml:35-41` — RustFS S3 `7900:9000` и admin console `7901:9001` опубликованы на все интерфейсы, креды `rustfsadmin/rustfsadmin`; `RUSTFS_CONSOLE_ENABLE: 'true'`.

**Impact:** dev-only, но если кто-то поднимет compose на сервере/ноутбуке в публичной сети — открытый S3/консоль с дефолтными кредами.

**Fix:** `allowedHosts: ['localhost', '127.0.0.1', 'filmony.localhost', ...]`; bind ports to `127.0.0.1:7900:9000`; генерировать креды в env; `RUSTFS_CONSOLE_ENABLE=false`; предупреждение в README.

---

### SEC-21 — [Low] Прод-контейнер от root

**Где:** `backend/Dockerfile` — нет `USER`; финальный `prod`-стейдж наследует root.

**Fix:**
```dockerfile
RUN useradd --create-home --uid 10001 appuser
USER appuser
```
Убедиться, что `/tmp` доступен для spooled-файлов; код не пишет в `/opt/app` (кроме alembic — ему нужен доступ к `alembic.ini`, read-only ок).

---

### SEC-22 — [Info] `host.endswith('kinopoisk.ru')`

**Где:** `services/kinopoisk/parse_url.py:17-20`.
`evilkinopoisk.ru` проходит проверку. Эксплуатации нет: из URL извлекается только числовой id, запрос идёт к API Кинопоиска, не к URL. Но проверку стоит сделать точной:
```python
if host not in {'kinopoisk.ru', 'www.kinopoisk.ru'}: raise ...
```

---

### SEC-23 — [Info] `httpx`-ошибки в Telegram-avatar дают 500

**Где:** `services/profile/get_telegram_avatar_bytes.py:54-57, 62-65, 70-73` и `resolve_telegram_avatar_url.py:67-70` ловят только `OSError`; `httpx.HTTPError` не является `OSError`.
`TelegramBotApiClient._post_json` не ловит транспортные ошибки.

**Impact:** при сбое Telegram — необработанный 500, шум в логах, возможный stack trace с URL (см. SEC-19).

**Fix:** ловить `httpx.HTTPError` (и `httpx.TimeoutException`) → `NotFound`/`UpstreamError` → 404/502; добавить тест с mock-исключением.

---

## 5. Dependency audit — детали и как воспроизвести

### 5.1 Backend

Прод-группа (то, что реально в образе):

```bash
cd backend
uv export --no-hashes --only-group prod --format requirements-txt -o /tmp/backend-prod-req.txt
# 49 пинов, ключевые:
# fastapi==0.136.1, starlette==1.3.1, pydantic==2.13.3, pyjwt==2.15.0,
# sqlalchemy==2.0.49, asyncpg==0.31.0, celery==5.6.3, redis==6.4.0,
# httpx==0.28.0, uvicorn==0.46.0, boto3==1.42.41, orjson==3.11.9
```

OSV `querybatch` (PyPI, version-specific) на 2026-12-07: **0 уязвимых пакетов из 49**.

Команда для повторной проверки (если `uv audit` доступен в uv ≥ 0.13.10):

```bash
cd backend
uv audit --frozen --preview-features audit-command
```

Если нет — сгенерировать `querybatch` и отправить в `https://api.osv.dev/v1/querybatch`, как делалось в аудите. Важно передавать `version` **на верхнем уровне query**, а не внутри `package`, иначе OSV вернёт все advisory пакета без фильтра по версии.

**Dev-группа** (`pytest`, `ruff`, `ipython`, `boto3`) в прод-образ не попадает (`Dockerfile` копирует из `builder`, а не из `dev`; `uv sync --group=prod`). Но `Dockerfile` `dev`-стейдж ставит dev — ок для локальной разработки.

### 5.2 Frontend

`npm audit --omit=dev`: 1 high, direct — `react-router` (см. SEC-04).
`npm audit` (полный): 7 advisories: `@cloudflare/vite-plugin` (high, via miniflare/wrangler/ws), `cross-spawn` (critical, Windows-only), `miniflare` (high, via ws), `minimatch` (low), `react-router` (high), `wrangler` (high, via miniflare), `ws` (high, DoS via pong, < 8.23.0). Всё, кроме react-router, — build/dev-chain (в прод-бандл не попадает), но исправить стоит.

```bash
cd frontend
npm audit --omit=dev
npm audit
npm audit fix
npm update wrangler @cloudflare/vite-plugin
```

### 5.3 Пробелы процесса

- CI-аудиты non-blocking (`continue-on-error: true`, `exit 0`) → уязвимость в runtime-зависимости не остановит мерж.
- `scripts/security-audit-backend.sh` может скачивать и исполнять установщик `uv` из интернета без проверки подписи.
- Нет `cargo audit` для `desktop` (Tauri/Rust), нет SBOM, нет lockfile-диффа в PR.
- Нет Dependabot/Renovate конфигурации в репозитории.

---

## 6. Что проверено и выглядит корректно

Это важно, чтобы следующий агент не «чинил» работающее.

1. **Проверка Telegram initData** (`services/auth/verify_telegram_init_data.py`):
   - HMAC-SHA256 с ключом `HMAC_SHA256(bot_token, "WebAppData")`;
   - `hmac.compare_digest` (constant-time);
   - `auth_date` с ограничением (прошлое/будущее);
   - `user.id` приводится к int; JSON парсится через orjson.
2. **Telegram Login Widget** (`verify_telegram_login_widget.py`):
   - secret = `SHA256(bot_token)`, как в документации;
   - `compare_digest`, `auth_date`.
3. **JWT** (`decode_session_jwt.py`):
   - алгоритм фиксирован `HS256` (нет alg-confusion);
   - проверяется `typ == 'session'`, `sub` → UUID;
   - PyJWT проверяет `exp` по умолчанию.
4. **CORS на живом стенде:**
   - `Origin: https://filmony.admin-garbata.lol` → `Access-Control-Allow-Origin` + credentials, `Vary: Origin`;
   - `Origin: https://evil.example` → **нет** `Access-Control-Allow-Origin` (браузер заблокирует);
   - preflight для `authorization,content-type` → 200, корректные headers.
5. **CSRF/IDOR в проверенных мутирующих путях:**
   - редактирование/удаление карточек и комментариев проверяет `user_id` (`services/cards/*`, `services/feed_posts/*`);
   - kick/end watch party — host-only (`services/watch_parties/kick_watch_party_member.py`, `end_watch_party.py`);
   - watch party snapshot — membership required (`get_watch_party.py`);
   - share карточки — только подписчикам (`share_user_card.py`);
   - watchlist invite — mutual follow (`AssertMutualWatchPartnerService`);
   - упоминания — только те, на кого автор подписан (`validate_inline_mention_tokens.py`);
   - taste quiz session — только guesser (`GetTasteQuizSessionService`).
6. **Telegram HTML-уведомления:** пользовательские строки экранируются `html.escape` в просмотренных notifier’ах (`notify_*`, `send_watchlist_invite_notification.py`, `send_watch_party_invite_notification.py`, `send_taste_quiz_complete_notification.py`). Stored HTML-injection в сообщения не найдена.
7. **Нет RCE/SQLi-паттернов:** нет `eval/exec/pickle/yaml.load/subprocess/shell=True`; SQL — SQLAlchemy ORM; `sa.text` только в миграциях/статике.
8. **Нет `dangerouslySetInnerHTML`/`innerHTML`/`eval` во фронте.** React-экранирование; markdown-рендереров нет.
9. **Секреты:** prod `.env` не в git, токен не в истории/бандле (см. SEC-12).
10. **Дефолтный JWT-секрет не активен на живом API** (см. SEC-06, проверено).
11. **Media-прокси:** ключи проверяются на префиксы и `..` (`utils/user_card_media_key.py`, `utils/feed_post_media_key.py`, `utils/reaction_asset_key.py`, `utils/avatar_photo_url.py`); traversal не найден.
12. **Аватарки:** sniff магии изображения + allowlist content-type (без SVG) — stored XSS через SVG не проходит.
13. **Загрузка аудио:** allowlist `audio/*` (но без sniff байтов — см. «не смотрено»).

---

## 7. Что ещё НЕ смотрено (обязательный чек-лист следующему агенту)

### P0 — сделать до следующего релиза

- [ ] **Telegram-бот как сервер.** Кода бота в репозитории нет (нет webhook/polling handler). Проверить в отдельном репо/сервисе:
  - валидация `initData`/`web_app_data`;
  - webhook secret (`X-Telegram-Bot-Api-Secret-Token`);
  - команды/админ-команды, callback data, deep-link `startapp`;
  - rate limit на сообщения, защита от спама;
  - обработка платежей (если есть);
  - хранение/ротация токена.
- [ ] **Полная матрица авторизации 135 эндпоинтов** (OpenAPI). Двухучётный sweep (user A vs user B) на каждый `{id}`:
  - cards, card comments, feed posts/comments, watchlist entries, watch parties (join/leave/kick/end/playback/messages/typing/invite), taste quiz sessions/invites (removed 2026-12), users/*/subscriptions, achievements pins (profile collection pins removed 2026-12 — `docs/features/remove-collection-pins.md`).
  - Автоматизировать: два тестовых аккаунта + pytest/httpx, ожидать 403/404, а не 200.
- [ ] **Race conditions**:
  - одновременное создание watchlist entry/card/comment/reaction (unique constraints, `IntegrityError`), двойные приглашения/уведомления;
  - `begin_nested` в `CreateWatchlistEntryService`; возможные частичные коммиты.
- [ ] **Celery tasks**:
  - идемпотентность (дубли уведомлений/DAU-метрик), retries, poison messages;
  - `recipient_user_ids_json` — валидация/лимит; untrusted kwargs;
  - те же SSRF-источники (poster URL) в задачах;
  - отсутствие Sentry/алертов на падения.
- [ ] **Инфраструктура** (не в репо): Caddyfile, `compose.yml` на VPS, firewall, Redis/Postgres:
  - Redis: bind/auth/TLS, доступность из интернета, отдельные DB;
  - Postgres: SSL, пароль, сетевой доступ, бэкапы;
  - R2: bucket policy, public access, CORS, жизненный цикл;
  - Cloudflare Workers/wrangler: env/secrets, routes.
- [ ] **Секреты**: выполнить ротацию по SEC-12, если файл/машина/бэкап были доступны третьим лицам; проверить историю shell (`~/.zsh_history`) на `export TG_APP_TOKEN=...`.

### P1 — важно, но можно в ближайший спринт

- [ ] **Полный dependency deep-dive**:
  - фронтенд: transitive-дерево, `npm ls`, bundle analyzer, SRI для сторонних скриптов;
  - desktop: `cargo audit`, `cargo deny`, Tauri CSP/permissions/capabilities;
  - Docker base images: digest pinning, `trivy`/`grype`;
  - Python: не только OSV, но и `uv audit`/`pip-audit` в CI с блокировкой.
- [ ] **Загрузки/медиа**:
  - валидация magic bytes для audio (сейчас только content-type);
  - image bombs (декодирование на клиенте), polyglot-файлы;
  - antivirus/ClamAV (опционально), `Content-Disposition`;
  - TTL/orphan cleanup, квоты.
- [ ] **Бизнес-логика**:
  - накрутка достижений/стриков/марафонов/taste quiz;
  - манипуляция рекомендаций глобальной ленты;
  - спам подписок/уведомлений/инвайтов, Telegram rate limits;
  - monthly personal digest / recap: не отдаёт ли чужие данные; TTL nudge state (маршруты weekly digest удалены 2026-12-29).
- [ ] **Файлы `manage_*.py`** (`manage_seed_*`, `manage_backfill_*`, `manage_rebuild_*`): запускаются с прод-кредами вручную; проверить destructive-операции, подтверждения, dry-run, отсутствие случайного запуска.
- [ ] **`scripts/load-fixtures.sh`**: сейчас по умолчанию грузит в `homelab-postgres/filmony` по env; добавить защиту «не прод» (проверка хоста/ENV), иначе после очистки PII можно случайно залить фикстуры в прод.
- [ ] **Логи/PII**: какие поля попадают в access/error логи, маскирование токенов/URL, retention, Sentry `before_send`, алерты.
- [ ] **CSRF PoC** на staging (см. SEC-05) и **SSRF canary** (SEC-02) — до/после.
- [ ] **Реальные устройства**: iOS WKWebView/Android WebView — cookie/SameSite/CSP, login widget, iframe playback; Telegram Desktop.

### P2 — nice to have

- [ ] DAST (OWASP ZAP) по staging с тестовым аккаунтом.
- [ ] Threat model/STRIDE для ключевых потоков (auth, share, watch party, playback).
- [ ] CSP reporting endpoint, HSTS preload (после проверки поддоменов).
- [ ] `Referrer-Policy` и `Permissions-Policy` на API/SPA.
- [ ] fuzz-тесты на парсеры URL (`parse_video_id`, `parse_kinopoisk_film_id`, `parse_qsl` initData).
- [ ] Бэкапы/restore-тест, runbook на инцидент утечки токена.

---

## 8. План фиксов по порядку (для агента-исполнителя)

Отмечать `[x]` по мере выполнения; на каждый пункт — отдельный PR/коммит с тестами.

### Спринт 1 — «Стоп-кровь»

- [ ] SEC-01: очистить PII из `fixtures/*.sql` и скриншотов; переписать git-историю; запросить purge у GitHub; уведомить затронутых.
- [ ] SEC-02: убрать фетч пользовательских URL; allowlist + private-IP блок + `follow_redirects=False`; тесты.
- [ ] SEC-03: лимиты Caddy (`request_body`), `max_length` в схемах, квоты загрузок, `max_length` для `guesser_user_ids`, SSE-лимиты.
- [ ] SEC-04: `react-router@^8.5.3`, `npm audit` в CI блокирующий для runtime.
- [ ] SEC-05: `SameSite=Lax` + Origin/`Sec-Fetch-Site`-проверка для cookie-auth мутаций; PoC на staging.

### Спринт 2 — Auth/секреты

- [ ] SEC-06: обязательный `AUTH_JWT_SECRET`, fail-fast в prod, тест.
- [ ] SEC-08: короткий TTL + refresh/revocation (`jti`/Redis), `Cache-Control: no-store`, cookie `__Host-`, перенос Bearer из `sessionStorage` в память.
- [ ] SEC-12: `chmod 600`, менеджер секретов, ротация (bot token/JWT/Kinopoisk/R2), gitleaks в CI.
- [ ] SEC-18: сократить окно, replay-cache для initData/login widget.
- [ ] SEC-19: редакция bot token в логах/Sentry.

### Спринт 3 — Perimeter/инфра

- [ ] SEC-07: HSTS/nosniff/Referrer-Policy/Permissions-Policy; CSP report-only → enforce; отключить Swagger/OpenAPI; урезать `/health/ready`.
- [ ] SEC-10: auth/кэш/ETag/rate limit для Telegram-avatar.
- [ ] SEC-09: allowlist/прокси для изображений; `referrerPolicy`; схемная валидация URL.
- [ ] SEC-11: SHA-пиннинг actions, `known_hosts`, permissions, blocking-аудиты, убрать `curl|sh`, environment approvals.
- [ ] SEC-20/21: dev-хардненинг, non-root контейнер.

### Спринт 4 — Приватность/мелочи

- [ ] SEC-13: SSE-лимиты (если не в спринте 1).
- [ ] SEC-14: relationship-проверки для batch-эндпоинтов.
- [ ] SEC-15/16/17: `returnTo`, `openExternalUrl`, iframe sandbox, CSV-safe.
- [ ] SEC-22/23: точный host-check, обработка `httpx`-ошибок.

---

## 9. Приложение A — безопасные команды воспроизведения

```bash
# Живой стенд: заголовки SPA/API
curl -sS -D - -o /dev/null https://filmony.admin-garbata.lol/
curl -sS -D - -o /dev/null https://filmony-api.admin-garbata.lol/health

# CORS: allowed/evil
curl -sS -D - -o /dev/null -H 'Origin: https://filmony.admin-garbata.lol' \
  https://filmony-api.admin-garbata.lol/api/hello
curl -sS -D - -o /dev/null -H 'Origin: https://evil.example' \
  https://filmony-api.admin-garbata.lol/api/hello

# Preflight
curl -sS -D - -o /dev/null -X OPTIONS \
  -H 'Origin: https://filmony.admin-garbata.lol' \
  -H 'Access-Control-Request-Method: POST' \
  -H 'Access-Control-Request-Headers: authorization,content-type' \
  https://filmony-api.admin-garbata.lol/api/feed-posts

# Публичные docs/health
curl -sS -o /tmp/openapi.json -w '%{http_code} %{size_download}\n' \
  https://filmony-api.admin-garbata.lol/openapi.json
curl -sS -w '\n%{http_code}\n' https://filmony-api.admin-garbata.lol/health/ready

# Невалидный initData
curl -sS -X POST -H 'Content-Type: application/json' \
  -d '{"init_data":"auth_date=1&hash=deadbeef"}' \
  https://filmony-api.admin-garbata.lol/api/auth/telegram

# Форж JWT дефолтным секретом (проверка, что дефолт не активен)
# python: jwt.encode({'sub': '<random-uuid>', 'typ': 'session', 'exp': now+3600},
#                    'development-only-change-me-32chars!!', algorithm='HS256')
# ответ должен быть 401 {"detail":"invalid session"} — если "user not found", секрет дефолтный (критично).

# Зависимости
cd backend && uv export --no-hashes --only-group prod --format requirements-txt -o /tmp/backend-prod-req.txt
cd frontend && npm audit --omit=dev && npm audit

# Git-гигиена
git ls-files vars/
git log --all --oneline -- vars/.env.production
git log --all -S '<telegram-user-id>' --oneline   # должно быть пусто после очистки

# Поиск уязвимых паттернов
grep -rnE 'follow_redirects=True|httpx.AsyncClient' backend/src
grep -rnE 'Request\(|client\.get\(|client\.post\(' backend/src | grep -v tests
grep -rnE 'dangerouslySetInnerHTML|innerHTML|eval\(' frontend/src
```

**Запрещено при проверке:** запускать `manage_*.py` на проде, грузить фикстуры в прод, брутфорсить auth, отправлять реальные Telegram-сообщения, ходить SSRF-тестами во внутреннюю сеть прода. Для SSRF/CSRF — только staging + canary-сервисы.

---

## 10. Приложение B — карта доказательств (файл:строка)

| Находка | Доказательство |
|---|---|
| SEC-01 | `fixtures/user.sql:2-3`; `fixtures/card_comment.sql:29-33`; `fixtures/user_subscription.sql:2-4`; `docs/assets/screenshots/06-passport.png`; GitHub API `"private": false` |
| SEC-02 | `services/telegram/send_bot_message.py:51-106`; `send_watchlist_invite_notification.py:239-240`; `create_planned_user_card.py:246-248,335-337,379-381`; `api/profile/schemas.py:71` |
| SEC-03 | `api/profile/me_routes.py:205-244`; `api/cards/routes.py:238-355,538-570`; `api/feed_posts/routes.py:185-219`; `api/auth/schemas.py:4-21`; `api/taste_quiz/schemas.py:90-93`; `services/watchlist/create_watchlist_entry.py:47-60`; `services/feed/global_feed_head_broker.py:39-63`; `api/watch_parties/routes.py:508+`; `api/catalog/routes.py:280-369`; `services/profile/get_telegram_avatar_bytes.py:48-79` |
| SEC-04 | `frontend/package.json:24`; `frontend/package-lock.json` node_modules/react-router 8.3.0; `npm audit` |
| SEC-05 | `api/auth/routes.py:23-36`; `deps/auth.py:16-40,46-67`; upload-ручки (см. SEC-03a) |
| SEC-06 | `conf/settings.py:79-83`; живой ответ 401 `invalid session` на форж |
| SEC-07 | `utils/app_utils.py:29-38`; `conf/settings.py:50-56`; curl-заголовки SPA/API; `/openapi.json` 200; `/docs/swagger` 200; `/health/ready` 200 с `checks` |
| SEC-08 | `conf/settings.py:81-82`; `issue_session_jwt.py`; `decode_session_jwt.py`; `filmonySession.ts:3-18`; `api/auth/routes.py:62-65` |
| SEC-09 | `api/feed_posts/schemas.py:17`; `services/feed_posts/create_feed_post.py:51-58`; `FeedPostCard.tsx:74-78`; `api/cards/schemas.py:31-33`; `create_user_card.py:174-184`; `create_planned_user_card.py:246-248` |
| SEC-10 | `api/profile/users_routes.py:140-156`; `services/profile/get_telegram_avatar_bytes.py:48-79` |
| SEC-11 | `.github/workflows/deploy.yml:18,27,30,37,60,74,96-98,101,116`; `ci-backend.yml:14-44`; `ci-frontend.yml:14-46`; `scripts/security-audit-backend.sh:15-18`; `.pre-commit-config.yaml` |
| SEC-12 | `vars/.env.production` (untracked, 0644); `git ls-files vars/`; `git log --all -- vars/.env.production` |
| SEC-13 | `services/feed/global_feed_head_broker.py:39-63`; `api/watch_parties/routes.py:508+` |
| SEC-14 | `api/watch_parties/routes.py:126-142`; `api/taste_quiz/routes.py:259-270`; `api/taste_quiz/schemas.py:90-93` |
| SEC-15 | `frontend/src/lib/sanitizeReturnTo.ts:1-10` |
| SEC-16 | `frontend/src/lib/openExternalUrl.ts:1-9`; `FilmWatchPage.tsx:722-728` |
| SEC-17 | `services/profile/export_my_user_cards_csv_telegram.py:28-33` |
| SEC-18 | `verify_telegram_init_data.py:17,39-41`; `verify_telegram_login_widget.py:14,34-36` |
| SEC-19 | `integrations/telegram/bot_api_client.py:44,60,77,98,111,115,123`; `send_bot_message.py:178-179,204-205,221-222,245-246` |
| SEC-20 | `frontend/vite.config.ts:57`; `docker-compose.yml:35-41` |
| SEC-21 | `backend/Dockerfile` (нет `USER`) |
| SEC-22 | `services/kinopoisk/parse_url.py:17-20` |
| SEC-23 | `services/profile/get_telegram_avatar_bytes.py:54-57,62-65,70-73`; `resolve_telegram_avatar_url.py:67-70` |

---

## 11. Итог для передающего агента

Минимальный набор, который нельзя откладывать: **SEC-01, SEC-02, SEC-03, SEC-04, SEC-05**. Они либо уже эксплуатируемы/уже привели к утечке PII, либо дают прямой ущерб без сложных условий. SEC-06/SEC-12 — обязательны к исправлению как процесс, даже если конкретный прод сейчас настроен верно: один забытый env-файл при следующем деплое = полный захват аккаунтов.

После фиксов повторить:

```bash
npm audit --omit=dev && cd ../backend && uv audit --frozen
# + staging E2E: TMA login, uploads, watchlist invite, SSRF canary, CSRF PoC, CSP check
```

Если что-то из раздела «НЕ смотрено» (бот, инфраструктура, IDOR-матрица) остаётся вне зоны этого репозитория — зафиксировать это в отдельном тикете с владельцем инфраструктуры, не считать аудит закрытым.
