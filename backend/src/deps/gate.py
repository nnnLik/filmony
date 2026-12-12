from typing import Annotated

from fastapi import Cookie, Depends, HTTPException, Request
from fastapi.security import HTTPAuthorizationCredentials, HTTPBearer
from sqlalchemy.ext.asyncio import AsyncSession

from conf import settings
from core.database import get_db
from deps.auth import _assert_cookie_mutation_allowed, _bearer_token
from models.gate_access_request import GateAccessRequest
from services.gate.decode_gate_session_jwt import DecodeGateSessionJwtService

_bearer = HTTPBearer(auto_error=False)


async def get_current_gate_request(
    request: Request,
    db: Annotated[AsyncSession, Depends(get_db)],
    bearer: Annotated[HTTPAuthorizationCredentials | None, Depends(_bearer)],
    session_cookie: Annotated[
        str | None,
        Cookie(alias=settings.auth_jwt.session_cookie_name),
    ] = None,
) -> GateAccessRequest:
    token = _bearer_token(bearer)
    if token is None and session_cookie and session_cookie.strip():
        _assert_cookie_mutation_allowed(request)
        token = session_cookie.strip()
    if not token:
        raise HTTPException(status_code=401, detail='not authenticated')
    try:
        gate_id = DecodeGateSessionJwtService().execute(token)
    except ValueError:
        raise HTTPException(status_code=401, detail='invalid gate session') from None

    row = await db.get(GateAccessRequest, gate_id)
    if row is None:
        raise HTTPException(status_code=401, detail='gate request not found')
    return row


CurrentGateRequest = Annotated[GateAccessRequest, Depends(get_current_gate_request)]
