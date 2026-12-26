# Feed freshness, card vibe audio, exclude-news toggle

Три связанные доработки глобальной ленты и карточек: автоподхват нового контента у верхней границы экрана, исправление загрузки и воспроизведения аудио «вайб» на создании и редактировании, переключатель «без новостей» на вкладках **Все** и **Не видел**.

## Свежесть ленты

- Пока пользователь вверху списка (`scrollY ≤ 12`), после бампа `liveHeadVersion` по SSE клиент один раз (debounce ~300–500 ms) перезапрашивает **активный** infinite query ленты — без `resetQueries` всего кэша.
- После успешного refetch `ackHeadVersion` совпадает с `liveHeadVersion`; устаревшая первая страница из `keepPreviousData` не залипает.
- Если пользователь прокрутил вниз, поведение как раньше: красная точка / FAB «обновить», без авто-refetch.
- После создания своей карточки или поста: `await invalidateQueries` по корню `globalFeedQueryRootKey` с `refetchType: 'active'`; при возврате на ленту учитывается `location.state.feedRefresh`.
- Воркер medianews: после poll-батча, в котором вставлены **новые** кластеры (не только 304 / дедуп), один раз вызывается `FeedHead.Bump` — новости поднимают SSE так же, как посты и карточки.

## Аудио на карточке

- Новые загрузки пишутся в RustFS под ключами `user_media/movie_card_audio/{userId}/…`.
- Legacy-ключи `card-audio/…` по-прежнему отдаются через тот же proxy.
- Клиент переписывает CDN и сырые ключи в `/api/cards/media/{fullKey}` (`movieCardAudioMedia`).
- Общий блок `CardVibeAudioSection` на создании (файл после create) и редактировании (preview + replace); лимит **8 MB** на клиенте и бэкенде.

## Без новостей в общей ленте

- В шапке ленты переключатель на **Все** и **Не видел** (состояние в `localStorage`); на вкладке **Новости** скрыт.
- При включении запросы идут с `exclude_news=true`; элементы `kind: "media_news"` не попадают в ответ для `kind=all` и `kind=not_seen`.
- Для `kind=news` параметр игнорируется — полный поток новостей без изменений.
- Ключи React Query и офлайн-кэш первой страницы учитывают `excludeNews`.

## API

- `GET /api/feed/global?kind=all|not_seen|news&exclude_news=true|false` — `exclude_news` действует только для `all` и `not_seen`.
- Загрузка и выдача аудио: существующие эндпоинты карточки + `GET /api/cards/media/{key}`.

## Связанные документы

- [Новости в глобальной ленте](media-news-rss-feed.md)
- [Audio vibe cards](audio-vibe-cards.md)
- Design: `docs/superpowers/specs/2026-12-26-feed-freshness-audio-news-design.md`
