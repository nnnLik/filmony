from typing import Annotated

from fastapi import APIRouter, Depends, HTTPException, Response
from sqlalchemy.ext.asyncio import AsyncSession

from api.auth.schemas import (
    TelegramAuthRequest,
    TelegramAuthResponse,
    TelegramWidgetAuthRequest,
    UserResponse,
)
from conf import settings
from core.database import get_db
from services.auth.errors import TelegramInitDataInvalidError, TelegramLoginWidgetInvalidError
from services.auth.issue_session_jwt import IssueSessionJwtService
from services.auth.upsert_telegram_user import UpsertTelegramUserService
from services.auth.verify_telegram_init_data import VerifyTelegramInitDataService
from services.auth.verify_telegram_login_widget import VerifyTelegramLoginWidgetService

router = APIRouter(prefix='/auth', tags=['auth'])


def _session_cookie_samesite() -> str:
    # Frontend and API share the same site (subdomains of one eTLD+1), so Lax still
    # sends the cookie on same-site XHR/fetch while blocking cross-site form POSTs.
    return 'lax'


def _set_session_cookie(response: Response, token: str) -> None:
    response.set_cookie(
        key=settings.auth_jwt.session_cookie_name,
        value=token,
        httponly=True,
        max_age=settings.auth_jwt.session_max_age_seconds,
        secure=settings.app.is_prod,
        samesite=_session_cookie_samesite(),
        path='/',
    )
    _set_no_store(response)


def _set_no_store(response: Response) -> None:
    response.headers['Cache-Control'] = 'no-store'
    response.headers['Pragma'] = 'no-cache'


def _clear_session_cookie(response: Response) -> None:
    response.delete_cookie(
        key=settings.auth_jwt.session_cookie_name,
        path='/',
        httponly=True,
        secure=settings.app.is_prod,
        samesite=_session_cookie_samesite(),
    )


@router.post('/telegram', response_model=TelegramAuthResponse)
async def auth_telegram(
    body: TelegramAuthRequest,
    response: Response,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> TelegramAuthResponse:
    verifier = VerifyTelegramInitDataService(bot_token=settings.telegram.bot_token)
    try:
        profile = verifier.execute(body.init_data)
    except TelegramInitDataInvalidError:
        raise HTTPException(status_code=401, detail='invalid init data') from None

    user = await UpsertTelegramUserService(db).execute(profile)
    token = IssueSessionJwtService().execute(user.id)
    _set_session_cookie(response, token)
    base = UserResponse.model_validate(user)
    return TelegramAuthResponse(**base.model_dump(), access_token=token)


@router.post('/telegram-widget', response_model=TelegramAuthResponse)
async def auth_telegram_widget(
    body: TelegramWidgetAuthRequest,
    response: Response,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> TelegramAuthResponse:
    verifier = VerifyTelegramLoginWidgetService(bot_token=settings.telegram.bot_token)
    try:
        profile = verifier.execute(
            user_id=body.id,
            auth_date=body.auth_date,
            hash_value=body.hash,
            first_name=body.first_name,
            last_name=body.last_name,
            username=body.username,
            photo_url=body.photo_url,
        )
    except TelegramLoginWidgetInvalidError:
        raise HTTPException(
            status_code=401,
            detail='invalid telegram login widget data',
        ) from None

    user = await UpsertTelegramUserService(db).execute(profile)
    token = IssueSessionJwtService().execute(user.id)
    _set_session_cookie(response, token)
    base = UserResponse.model_validate(user)
    return TelegramAuthResponse(**base.model_dump(), access_token=token)


@router.post('/logout')
async def auth_logout(response: Response) -> dict[str, str]:
    _clear_session_cookie(response)
    _set_no_store(response)
    return {'status': 'ok'}
