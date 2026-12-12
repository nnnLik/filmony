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
from services.auth.resolve_telegram_auth import (
    ResolveTelegramAuthResult,
    ResolveTelegramAuthService,
)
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


def _auth_response_from_result(result: ResolveTelegramAuthResult) -> TelegramAuthResponse:
    if result.account_kind == 'member' and result.user is not None:
        base = UserResponse.model_validate(result.user)
        return TelegramAuthResponse(
            account_kind='member',
            access_token=result.access_token,
            id=base.id,
            gate_request_id=None,
            telegram_user_id=base.telegram_user_id,
            username=base.username,
            first_name=base.first_name,
            last_name=base.last_name,
            photo_url=base.photo_url,
            language_code=base.language_code,
        )
    gate = result.gate_request
    assert gate is not None
    return TelegramAuthResponse(
        account_kind='gate_pending',
        access_token=result.access_token,
        id=None,
        gate_request_id=gate.id,
        telegram_user_id=gate.telegram_user_id,
        username=gate.username,
        first_name=gate.first_name,
        last_name=gate.last_name,
        photo_url=gate.photo_url,
        language_code=gate.language_code,
    )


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

    resolved = await ResolveTelegramAuthService.build(db).execute(profile)
    _set_session_cookie(response, resolved.access_token)
    return _auth_response_from_result(resolved)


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

    resolved = await ResolveTelegramAuthService.build(db).execute(profile)
    _set_session_cookie(response, resolved.access_token)
    return _auth_response_from_result(resolved)


@router.post('/logout')
async def auth_logout(response: Response) -> dict[str, str]:
    _clear_session_cookie(response)
    _set_no_store(response)
    return {'status': 'ok'}
