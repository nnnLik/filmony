# Remove achievements & gamification (passport / marathons / pins)

## Metadata
| Field | Value |
|-------|-------|
| Feature slug | `remove-achievements-gamification` |
| Status | `backlog` |
| Priority | when promoted |
| Created | 2026-12-21 |

## Problem
Продуктовая линия achievements (v1 collection pins, v2 unified, паспортные штампы, марафоны, редкость, пины, unlock toast/Telegram) **отменена**. В коде и UI остаются следы; в `.cursor` были эпики `achievements-rarity-profile-pins` и `achievements-v2-unified` — сняты с беклога.

## Goal
Убрать из Filmony **всё, что связано с ачивками и геймификацией профиля**, без поломки коллекций как каталога подборок (прогресс по оценкам — оставить, если не завязан только на achievements).

## Scope (in)

### Backend (`apps/backend-go/`)
- Домен `internal/achievements/`, HTTP handlers achievements/gamification, sqlc `achievements.sql`, миграции таблиц (`achievement`, `user_achievement`, pins, rarity и т.д.) — **drop или deprecate** по плану миграции.
- `internal/gamification/` (passport stamps, marathons, rated directors/franchises для штампов) — удалить или свернуть до нуля публичного API.
- Worker/Telegram: задачи unlock DM, recalculate rarity — удалить.
- Убрать поля achievements из feed posts (`achievement_slug` и т.п.), если есть.
- Обновить `collections-core`: убрать completion → achievement hook; только прогресс подборки.
- Тесты: удалить/переписать integration под отсутствие endpoints.

### Frontend (`apps/frontend/`)
- UI: вкладки/блоки «Награды», achievement pins, compare, share achievement to feed, passport/marathon в статах — удалить.
- API types/clients для `/api/me/achievements`, gamification endpoints — удалить.
- Очистить маршруты и query keys.

### Docs & Cursor
- Удалить/архивировать `docs/features/*achievement*`, `*gamification*`.
- Удалить `.cursor/features/achievements-*`, `.cursor/archive/active/achievements-*`, планы v2.
- Почистить cross-ref в `collections-core/feature.md` (achievement hook) при closeout этой фичи.

## Out of scope
- **Oscar film badges** (`film-award-badges`) — метаданные на фильме, не user achievements.
- **Collection pins & progress** — остаются как каталог (если продукт подтверждает).

## Acceptance
- [ ] Нет публичных API для achievements / passport / marathon pins.
- [ ] Нет UI наград и геймификации в профиле и ленте.
- [ ] Goose-миграция: drop или безопасный deprecate таблиц (согласовать с prod).
- [ ] `make backend-test` + `npm run lint && npm run build` зелёные.
- [ ] Spec-эпики `achievements-rarity-profile-pins`, `achievements-v2-unified` удалены из репо; этот slug — единственный tracker по теме.

## Supersedes (cancelled)
- `achievements-rarity-profile-pins`
- `achievements-v2-unified`
- `profile-gamification-stamps` (как продуктовая цель)
