# UI visual redesign

Пошаговый визуальный редизайн Mini App: от дизайн-токенов до полировки поиска и пустых состояний. Все восемь фаз доставлены в одном эпике.

See also: [Monthly recap](monthly-recap.md) (phase 5 touches recap slides).

## Phases

### Phase 0 — Tokens, fonts, states

Базовая дизайн-система: цветовые/типографические токены, шрифты, состояния интерактивных элементов (hover, pressed, disabled). Единая опора для последующих фаз.

### Phase 1 — Visible fixes

Точечные улучшения без смены информационной архитектуры:

- баннер monthly recap на профиле;
- корректный bottom safe-area inset;
- `ContextTagChip`;
- увеличенное кольцо рейтинга;
- приглушённый контраст вторичного текста (`muted`).

### Phase 2 — Poster palette

Колонки палитры постера (backend + API), отдача полей клиенту, «wash» фона/акцентов в UI от доминантных цветов постера.

### Phase 3 — Motion & feed density

- swipe-to-rate при создании, редактировании и в детали своей карточки (не в ленте);
- parallax на ключевых экранах;
- переключатель плотности ленты (filmstrip feed toggle).

### Phase 4 — Bottom navigation

Кнопка **Create** по центру нижней навигации (primary FAB-логика в таб-баре).

### Phase 5 — Monthly recap richness

Расширение слайдов monthly recap:

- longest film;
- genre radar;
- heatmap cells;
- 3D-презентация избранного.

Связь с digest/recap API — см. [Monthly recap](monthly-recap.md).

### Phase 6 — Collection journey

- route map коллекции;
- filmstrip progress;
- milestones по прогрессу коллекции.

### Phase 7 — Search & empty states

- размытые постеры в поиске;
- skeleton-загрузка;
- glow на чипах фильтров;
- игривые empty states.

## Verification

| Area | Check |
|------|--------|
| Frontend | `lint`, `build`, unit/component tests — pass |
| Backend | `lint`, unit tests — pass |
| Backend integration | monthly recap / digest integration tests — pass |
| Database | миграции применены на целевом окружении (`migrate` applied) |

Эпик считается закрытым при зелёных проверках выше и наличии всех восьми фаз в продакшен-ветке.
