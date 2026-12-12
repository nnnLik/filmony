from __future__ import annotations

from typing import Annotated

from fastapi import APIRouter, Depends, HTTPException
from pydantic import BaseModel
from sqlalchemy.ext.asyncio import AsyncSession

from core.database import get_db
from deps.gate import CurrentGateRequest
from models.gate_access_request import GateAccessRequest
from services.gate.request_gate_access_cool import RequestGateAccessCoolService

router = APIRouter(prefix='/gate', tags=['gate'])


class GateStatusResponse(BaseModel):
    gate_request_id: str
    telegram_user_id: int
    username: str | None
    first_name: str | None
    last_name: str | None
    photo_url: str | None
    language_code: str | None
    cool_requested_at: str | None


def _status_from_row(row: GateAccessRequest) -> GateStatusResponse:
    cool = row.cool_requested_at.isoformat() if row.cool_requested_at is not None else None
    return GateStatusResponse(
        gate_request_id=str(row.id),
        telegram_user_id=row.telegram_user_id,
        username=row.username,
        first_name=row.first_name,
        last_name=row.last_name,
        photo_url=row.photo_url,
        language_code=row.language_code,
        cool_requested_at=cool,
    )


@router.get('/status', response_model=GateStatusResponse)
async def gate_status(gate: CurrentGateRequest) -> GateStatusResponse:
    return _status_from_row(gate)


@router.post('/request-cool', response_model=GateStatusResponse)
async def gate_request_cool(
    gate: CurrentGateRequest,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> GateStatusResponse:
    service = RequestGateAccessCoolService.build(db)
    try:
        row = await service.execute(gate.id)
    except RequestGateAccessCoolService.GateAccessRequestNotFound:
        raise HTTPException(status_code=401, detail='gate request not found') from None
    return _status_from_row(row)
