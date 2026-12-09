from __future__ import annotations

from typing import Annotated

from fastapi import Depends, HTTPException

from deps.auth import CurrentUser
from models.user import User
from services.developer.is_developer import IsDeveloperService


async def require_developer(user: CurrentUser) -> User:
    """Allows only users in the developer allowlist.

    The check uses ``User.telegram_user_id`` loaded from the database, which is
    written from verified Telegram initData. Client-provided fields are ignored.
    """
    if not IsDeveloperService.build().execute(user):
        raise HTTPException(status_code=403, detail='developer access required')
    return user


RequireDeveloper = Annotated[User, Depends(require_developer)]
