# Implementation Plan

## Feature

- Slug: `monthly-recap-upgrade`
- Source spec: `.cursor/features/monthly-recap-upgrade/feature.md`
- Status: **spec / queued** — implementation starts only after HOT promotion
- HOT: not in progress (cap 2 already used)

## Goal

Сделать месячный рекап коротким, точным и детерминированным: ядро всегда на месте, остальные слайды — модули по данным, редкие сюрпризы только когда данные это подтверждают. Годовая «личность» остаётся в итогах года.

## Assumptions

- Работаем поверх уже отгруженной колоды `MonthlyRecapDeck`, не возвращаем scroll-страницу.
- Навигация (свайп, тап, клавиатура) уже есть; фаза 1 — регрессия и выравнивание.
- Реестр модулей сначала повторяет текущий состав: cover, volume, top?, taste?, people?, finale.
- Семя = пользователь + год + месяц. Перезагрузка не меняет набор слайдов и варианты копирайта.
- Месяц = UTC, дата карточки `COALESCE(completed_at, created_at)`.
- Порог показа остаётся `total_rated > 0`, пока владелец не поднимет минимум.
- `new_stamps`, `marathons_unlocked`, `achievements_unlocked`, achievement `rarity_percent` в новые модули не входят.
- Default visibility не меняем, пока владелец не решит иначе.
- Фаза 8 не начинается без отдельного «да» после замера запросов.
- Backend-тесты только через Docker (`make backend-test`).
- Коммиты и выкладка — только по просьбе владельца. Автодеплой `master` учитывать при релизе фаз.

## Proposed defaults (until owner decides)

| Decision | Default for planning |
|----------|----------------------|
| Surprise frequency | max 1 / month |
| Quiet month | recap from 1 rated card |
| Month mood word | skip for now |
| Share button | copy public link only |
| Phase 8 | measure first, then decide |
| Public by default | leave current opt-out |
| Marathon surprise | do not use |
| Games in volume copy | keep current «фильм» until decided |

## Step-by-Step Plan

### Before coding (when promoted)

0.1. Прочитать эту спеку и свежий код колоды: `monthlyRecapSlides.ts`, `MonthlyRecapDeck.tsx`, `MonthlyRecapSlideView.tsx`, `internal/monthlyrecap/*`.
0.2. Зафиксировать открытые решения владельца в `progress.md`. Если решения нет — идти по таблице defaults.
0.3. Снять скриншоты текущей колоды на тестовом аккаунте: тихий месяц, обычный месяц, финал, публичная ссылка.

### Phase 0 — finale and captions (frontend)

1.1. Оставить на финале одну кнопку «Поделиться», действие — `copyMonthlyRecapPublicLink`.
1.2. Убрать повтор года с обложки, месяц оставить главным.
1.3. Поправить подписи, которые сейчас расходятся с данными.
1.4. Не возвращать PNG/Web Share в эту кнопку, пока владелец не попросит отдельную функцию картинки.

### Phase 1 — navigation regression (frontend)

2.1. Проверить свайп, тап-зоны, стрелки, Escape, «Назад» / «Далее» на месячной колоде.
2.2. Сверить с `YearRecapDeck.tsx`. Чинить только найденные расхождения.

### Phase 2 — module registry (frontend)

3.1. Ввести тип модуля: `id`, `eligible`, `score`, `family`, `render`.
3.2. Перенести текущие слайды в реестр без изменения состава колоды.
3.3. Отбор: ядро всегда; остальные eligible → score + seed; лимит 7–8; максимум два модуля семьи.
3.4. Тесты: eligibility, лимит, семьи, стабильность при повторном вызове с тем же семенем, различие при другом месяце или пользователе.

### Phase 3 — weekday rhythm (frontend)

4.1. Модуль `rhythm`: семь столбцов, агрегация `activity_days` по дню недели UTC.
4.2. `eligible`: не меньше 4 дней с оценками.
4.3. Тесты на порог и на сумму столбцов.

### Phase 4 — previous month compare (backend + frontend)

5.1. Переиспользовать `PreviousCalendarMonth` и текущие `vs_previous_*`.
5.2. Добавить недостающие поля сравнения только если UI модуля их требует. Имена можно оставить `vs_previous_*` либо явно завести `prev_*` / `delta_*` с обратной совместимостью.
5.3. Модуль скрыт, если прошлый месяц пустой (`vs_previous_* == null`).
5.4. Не формулировать сравнение как давление («ты почти», «хуже всех»).
5.5. Integration/unit tests: дельты, январь, пустой прошлый месяц.

### Phase 5 — against the crowd (backend + frontend)

6.1. Вынести расчёт из `internal/profile/rating_contrast.go` в функцию, пригодную для профиля и месячного окна.
6.2. Добавить месячный срез в recap payload, только если внешних оценок достаточно.
6.3. Модуль `against_crowd` на фронте.
6.4. Тесты: профиль не регрессирует; месяц без внешних оценок не получает слайд.

### Phase 6 — copy (frontend)

7.1. Создать `apps/frontend/src/lib/copy/monthlyRecap.ts`.
7.2. Перенести подписи колоды из компонентов и `monthlyRecapSlides.ts` / share helpers, которые остаются в скоупе.
7.3. 2–3 варианта подводки на слайд, выбор по данным и семени.
7.4. Тесты на выбор варианта и на отсутствие случайной смены после reload.

### Phase 7 — surprises on current payload (frontend)

8.1. Модули: новая страна, верность режиссёру, франшиза, прогресс коллекции.
8.2. У каждого модуля порог минимальных данных.
8.3. Не больше одного сюрприза; метка редкости.
8.4. Не подключать штампы, марафоны, достижения.
8.5. Тесты на пороги и на «максимум один сюрприз».
8.6. Ручная проверка на нескольких аккаунтах: сюрприз не должен врать.

### Phase 8 — history surprises (backend, gated)

9.1. Сначала замер: стоимость запросов паузы 60+ дней и рекорда месяца.
9.2. Записать цифры в `progress.md` и остановиться для решения владельца.
9.3. Если фаза одобрена: поля payload + модули; при дорогих запросах — precompute.
9.4. Тесты на отсутствие ложного рекорда и ложного «возвращения».

### Phase 9 — finale question and postcard (frontend)

10.1. Финал: «Что посмотрим в {следующем месяце}?»
10.2. Открытка из тех же данных, что видимые слайды, максимум три строки.
10.3. Если картинка шеринга к этому моменту всё ещё выключена, открытка остаётся экранным кадром, не отдельным share-flow, пока владелец не вернёт картинку.

### Closeout (later)

11.1. `result.md`, `docs/features/monthly-recap-upgrade.md`, обновить `docs/features/monthly-recap.md` и `monthly-recap-deck.md`.
11.2. HOT / BACKLOG / один closeout-лог.
11.3. После продового выпуска — предложить пост в ленте, если владелец захочет.

## Files Expected To Change

Frontend:

- `apps/frontend/src/lib/monthlyRecapSlides.ts` — реестр или переход на него
- `apps/frontend/src/components/monthlyRecap/MonthlyRecapDeck.tsx`
- `apps/frontend/src/components/monthlyRecap/MonthlyRecapSlideView.tsx`
- `apps/frontend/src/lib/monthlyRecapShare.ts`
- `apps/frontend/src/lib/copy/monthlyRecap.ts` (новый)
- `apps/frontend/src/api/profileTypes.ts`
- `apps/frontend/src/index.css` — только если новым слайдам нужны стили
- `apps/frontend/src/lib/__tests__/monthlyRecapSlides.test.ts` и новые тесты реестра / ритма / сюрпризов
- страницы `MonthlyRecapPage.tsx`, `PublicMonthlyRecapPage.tsx` — только если меняется пустое состояние или шаринг

Backend (фазы 4, 5, 8):

- `apps/backend-go/internal/monthlyrecap/response.go`
- `apps/backend-go/internal/monthlyrecap/build.go`
- `apps/backend-go/internal/monthlyrecap/period.go`
- `apps/backend-go/db/queries/monthlyrecap.sql`
- `apps/backend-go/internal/profile/rating_contrast.go` и новый общий helper
- `apps/backend-go/tests/unit/` и/или `tests/integration/` для новых/изменённых полей

Не трогать без отдельного решения:

- default `monthly_recap_visibility`
- year recap slides / archetype
- achievements / gamification tables

## Verification Plan

После каждой фазы:

- `cd apps/frontend && npm run lint && npm run build && npm run test`
- для фаз 4, 5, 8: `make backend-test` в Docker
- ручная проверка на тестовом аккаунте: тихий месяц, обычный месяц, месяц без прошлого сравнения, публичная ссылка, скрытый месяц
- скриншоты «до» / «после» для визуальных фаз 0, 3, 7, 9
- результаты в `progress.md`

Регрессии, которые нельзя сломать:

- 6 текущих типов слайдов до включения новых модулей
- hide / public 404
- latest = previous complete UTC month
- digest routes продолжают отдавать совместимый payload

**Backend tests:** фазы 0–3, 6, 7, 9 — N/A, если payload не менялся. Фазы 4, 5, 8 — обязательны: дельты прошлого месяца, январь, пустой прошлый месяц, contrast helper, месячный contrast, при одобрении фазы 8 — пауза и рекорд. Классификация unit vs integration — skill `backend-unit-integration-tests`. Запуск только Docker.

## Risks And Mitigations

- Risk: фаза 2 меняет состав колоды раньше новых модулей.
  - Mitigation: сначала parity-тесты на текущий `buildMonthlyRecapSlides`.
- Risk: автодеплой уносит сырую фазу в prod.
  - Mitigation: релиз по фазам; не пушить в `master` без проверки.
- Risk: сюрприз срабатывает на шум.
  - Mitigation: порог данных + ручная проверка нескольких аккаунтов.
- Risk: месячные слайды повторяют итоги года.
  - Mitigation: не добавлять архетип и годовые формулировки личности.
- Risk: новые слайды сядут на штампы/марафоны перед их удалением.
  - Mitigation: эти поля вне скоупа сюрпризов.
- Risk: «Поделиться» копирует публичную ссылку при default-public.
  - Mitigation: не менять visibility втихую; решение владельца отдельно.
- Risk: фаза 8 тормозит открытие рекапа.
  - Mitigation: замер до реализации; иначе precompute или отказ.
- Risk: лимит 7–8 выкинет полезный модуль.
  - Mitigation: ядро не вытесняется; score + family cap документировать в тестах.

## Suggested implementation order later

1. Фазы 0–3 (фронтенд, без бэкенда).
2. Фаза 6 можно сразу после реестра, чтобы новые слайды не плодили строки в компонентах.
3. Фазы 4–5 (бэкенд + тесты).
4. Фаза 7.
5. Фаза 9.
6. Фаза 8 только после замера и решения владельца.
