# Feature Request Template

## Metadata
- Feature slug: `feed-freshness-audio-news`
- Title: Feed freshness, card vibe audio, exclude-news toggle
- Status: implemented
- Author: r.makkhmudov
- Created at: 2026-12-26
- Priority: high
- Target area: backend + frontend

## Problem
- What user/problem are we solving?
  1. Новые карточки, посты и новости не появляются сразу в ленте: `staleTime` 2 мин, `keepPreviousData`, снимок первой страницы в IndexedDB; при создании карточки `invalidateQueries` без await; SSE только поднимает `liveHeadVersion` и требует FAB; ingest medianews не бампит head.
  2. Аудио «вайб» карточки: на создании нет UI загрузки; на редактировании ключи в `card-audio/`, а proxy/Telegram ждут `user_media/movie_card_audio/`; нет плеера; CDN + `crossOrigin=anonymous` ломают CORS.
  3. Нужен переключатель «без новостей» на **Все** и **Не видел**; вкладка **Новости** без изменений.
- Why is this important now?
  Лента и medianews уже в проде; правки сужают расхождение между live head и UI, чинят давно сломанное аудио и дают контроль плотности новостей в общей ленте.

## Scope
- In scope:
  - При `scrollY <= 12` и `liveHeadVersion > ackHeadVersion` — один debounced refetch активного infinite query (не `resetQueries` всего стека).
  - При прокрутке вниз — FAB/точка как сейчас, без авто-refetch.
  - После своего create card/post — `await invalidateQueries` на `globalFeedQueryRootKey` с `refetchType: active`; `FeedPage` учитывает `location.state.feedRefresh`.
  - После принудительного head refresh наверху — не показывать устаревший список из `keepPreviousData`.
  - Medianews: один `FeedHead.Bump` за poll batch только если вставлены новые кластеры.
  - Без optimistic prepend карточки; без глобального снижения `staleTime`.
  - Префикс загрузки аудио: `user_media/movie_card_audio/{userId}/`; legacy `card-audio/` через mapping в proxy; `movieCardAudioSrc` → `/api/cards/media/{key}`; общий `CardVibeAudioSection` на create (pending file после create) и edit (preview); лимит 8 MB.
  - Query `exclude_news` на `GET /api/feed/global`; для `kind=news` игнорируется; sqlc без UNION news для all/not_seen; toggle в localStorage; ключи кэша и React Query с `excludeNews`; на **Новости** toggle скрыт/disabled.
- Out of scope:
  - Миграция legacy-ключей в S3.
  - Серверный sync флага exclude news.
  - Скрытие новостей на вкладке **Новости**.
  - Optimistic prepend; глобальный `staleTime` ниже 2 мин.
  - Bump head на каждый upsert item medianews.

## Functional Requirements
- [x] Scroll-top debounced refetch при новом head; ack после успешного refetch.
- [x] FAB/dot без авто-refetch при `scrollY > 12`.
- [x] Create card/post await invalidation + `feedRefresh` navigation state.
- [x] `keepPreviousData` не оставляет stale list после head refresh наверху.
- [x] Medianews poll: один bump на batch при новых кластерах.
- [x] Upload audio в новый prefix; proxy отдаёт legacy и новые ключи.
- [x] `CardVibeAudioSection` на create и edit; 8 MB.
- [x] `exclude_news=true` убирает `media_news` из all/not_seen; toggle в UI; кэш по `(kind, excludeNews)`.

## Acceptance Criteria
- [x] При SSE и позиции вверху ленты новые элементы видны без нажатия FAB (в разумных пределах debounce).
- [x] После создания своей карточки она появляется в ленте без ожидания 2 мин stale.
- [x] После poll medianews с новым кластером head растёт один раз; клиент наверху подхватывает новость.
- [x] Аудио, загруженное при создании/редактировании, воспроизводится через proxy.
- [x] Toggle «без новостей» на **Все**/**Не видел** скрывает `media_news`; **Новости** показывает полный поток.
- [x] `make backend-test` и `cd apps/frontend && npm run lint && npm run build` проходят.

## Constraints
- Technical constraints:
  - Go backend: `apps/backend-go/`, sqlc, Docker tests.
  - Design spec: `docs/superpowers/specs/2026-12-26-feed-freshness-audio-news-design.md`.
  - Не редактировать HOT при старте (cap 2 `in_progress`); работа из BACKLOG / `active/` без HOT.
- Product/design constraints:
  - Новости остаются глобальными; exclude только клиентский фильтр запроса на двух вкладках.

## References
- Related issue/ticket: none
- Related files/modules:
  - `docs/superpowers/specs/2026-12-26-feed-freshness-audio-news-design.md`
  - `apps/frontend/src/pages/FeedPage.tsx`
  - `apps/frontend/src/hooks/useGlobalFeed.ts`
  - `apps/frontend/src/pages/CreateCardPage.tsx` (or equivalent create flow)
  - `apps/backend-go/internal/feed/global.go`
  - `apps/backend-go/internal/medianews/poll.go`
  - `apps/backend-go/internal/transport/http/api/handlers_feed.go`
  - Card audio upload and `/api/cards/media/` handlers
