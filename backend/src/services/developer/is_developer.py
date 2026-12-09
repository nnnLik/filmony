from __future__ import annotations

from dataclasses import dataclass

from const.developers import is_developer_telegram_id
from models.user import User


@dataclass(frozen=True, slots=True)
class IsDeveloperService:
    """Checks whether a user is in the developer allowlist.

    The only input is ``User.telegram_user_id``, which is written from verified
    Telegram initData. No request field, header, or client flag is consulted.
    """

    @classmethod
    def build(cls) -> IsDeveloperService:
        return cls()

    def execute(self, user: User) -> bool:
        return is_developer_telegram_id(user.telegram_user_id)
