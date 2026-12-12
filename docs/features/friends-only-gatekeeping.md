# Закрытая версия: gate и «все друзья»

## Поведение
- **Новые** Telegram-аккаунты не попадают в `user` до одобрения. При первом входе в TMA — полноэкранная картинка и кнопка **«Я крутой»** (тост «Скоро проверим»).
- **Участники** (уже в системе) автоматически считаются друзьями друг с другом; подписки отключены (POST/DELETE → 403).
- **Одобрение** только у разработчика (`makhm_ra`, Telegram ID `475835202`): «Настройки профиля» → «Очередь доступа в закрытую версию».
- После одобрения бот отправляет в Telegram вторую картинку («Добро пожаловать в Filmony!»).

## API
- `POST /api/auth/telegram` — `account_kind`: `member` | `gate_pending`.
- `GET /api/gate/status`, `POST /api/gate/request-cool` — для gate-токена.
- `GET /api/me/gate-access-requests`, `POST /api/me/gate-access-requests/{id}/approve` — только developer.

## Ассеты
- `frontend/public/gate/pending.jpg`, `approved.jpg`
- `backend/assets/gate/approved.jpg` — для отправки ботом