from typing import Annotated

from fastapi import Cookie, Depends, HTTPException, Request
from fastapi.security import HTTPAuthorizationCredentials, HTTPBearer
from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from conf import settings
from core.database import get_db
from models.user import User
from services.auth.decode_session_jwt import DecodeSessionJwtService

_bearer = HTTPBearer(auto_error=False)

_SAFE_METHODS = frozenset({'GET', 'HEAD', 'OPTIONS'})


def _bearer_token(bearer: HTTPAuthorizationCredentials | None) -> str | None:
    if bearer and bearer.scheme.lower() == 'bearer' and bearer.credentials.strip():
        return bearer.credentials.strip()
    return None


def _assert_cookie_mutation_allowed(request: Request) -> None:
    """Reject cookie-authenticated state-changing requests that did not originate from us.

    Cookie auth on unsafe methods is only accepted when the browser marks the request
    as same-origin (``Sec-Fetch-Site``) or the ``Origin`` header is an allowed origin.
    This closes the CSRF gap for ``multipart/form-data`` (a "simple" request that
    skips CORS preflight) while keeping the Bearer flow untouched.
    """
    if request.method in _SAFE_METHODS:
        return
    fetch_site = request.headers.get('sec-fetch-site')
    if fetch_site is not None and fetch_site not in {'same-origin', 'same-site', 'none'}:
        raise HTTPException(status_code=403, detail='csrf origin rejected')
    origin = request.headers.get('origin')
    if origin is not None and origin not in settings.app.CORS_ALLOW_ORIGINS:
        raise HTTPException(status_code=403, detail='csrf origin rejected')


async def get_current_user(
    request: Request,
    db: Annotated[AsyncSession, Depends(get_db)],
    bearer: Annotated[HTTPAuthorizationCredentials | None, Depends(_bearer)],
    session_cookie: Annotated[
        str | None,
        Cookie(alias=settings.auth_jwt.session_cookie_name),
    ] = None,
) -> User:
    token = _bearer_token(bearer)
    if token is None and session_cookie and session_cookie.strip():
        _assert_cookie_mutation_allowed(request)
        token = session_cookie.strip()
    if not token:
        raise HTTPException(status_code=401, detail='not authenticated')
    try:
        uid = DecodeSessionJwtService().execute(token)
    except ValueError:
        raise HTTPException(status_code=401, detail='invalid session') from None

    result = await db.execute(select(User).where(User.id == uid))
    user = result.scalar_one_or_none()
    if user is None:
        raise HTTPException(status_code=401, detail='user not found')
    return user


CurrentUser = Annotated[User, Depends(get_current_user)]


async def get_optional_user(
    request: Request,
    db: Annotated[AsyncSession, Depends(get_db)],
    bearer: Annotated[HTTPAuthorizationCredentials | None, Depends(_bearer)],
    session_cookie: Annotated[
        str | None,
        Cookie(alias=settings.auth_jwt.session_cookie_name),
    ] = None,
) -> User | None:
    token = _bearer_token(bearer)
    if token is None and session_cookie and session_cookie.strip():
        try:
            _assert_cookie_mutation_allowed(request)
        except HTTPException:
            return None
        token = session_cookie.strip()
    if not token:
        return None
    try:
        uid = DecodeSessionJwtService().execute(token)
    except ValueError:
        return None

    result = await db.execute(select(User).where(User.id == uid))
    return result.scalar_one_or_none()


OptionalUser = Annotated[User | None, Depends(get_optional_user)]
