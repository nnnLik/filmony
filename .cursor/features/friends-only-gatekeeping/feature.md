# friends-only-gatekeeping

## Scope
- Закрыть регистрацию: новые Telegram-пользователи не становятся `User` до одобрения.
- Убрать подписки/подписчиков: все существующие участники считаются «друзьями» друг с другом.
- Экран ожидания в TMA: картинка gate, кнопка «Я крутой» → тост «Скоро проверим».
- Одобрение только `makhm_ra` (developer allowlist, telegram id 475835202): список ожидающих + approve.
- После approve — бот отправляет вторую картинку в Telegram.

## Acceptance
- [ ] Неизвестный telegram id после `/api/auth/telegram` получает `account_kind=gate_pending`, без строки в `user`.
- [ ] `POST /api/gate/request-cool` помечает заявку; UI показывает тост.
- [ ] `GET/POST /api/me/gate-access-requests` только для developer; approve создаёт User и шлёт фото.
- [ ] POST/DELETE subscriptions → 403; mutual-partner фильтр = все пользователи.
- [ ] Frontend: gate screen, админ-очередь в настройках разработчика, убран follow UI.
- [ ] pytest + frontend lint/build.