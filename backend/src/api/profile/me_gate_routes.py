from __future__ import annotations

from typing import Annotated
from uuid import UUID

from fastapi import APIRouter, Depends, HTTPException
from pydantic import BaseModel
from sqlalchemy.ext.asyncio import AsyncSession

from api.auth.schemas import UserResponse
from core.database import get_db
from deps.developer import RequireDeveloper
from models.gate_access_request import GateAccessRequest
from services.gate.approve_gate_access_request import ApproveGateAccessRequestService
from services.gate.list_pending_gate_access_requests import ListPendingGateAccessRequestsService

router = APIRouter(prefix='/me', tags=['gate-admin'])


class GateAccessRequestItem(BaseModel):
    id: UUID
    telegram_user_id: int
    username: str | None
    first_name: str | None
    last_name: str | None
    photo_url: str | None
    language_code: str | None
    cool_requested_at: str | None
    created_at: str

    model_config = {'from_attributes': True}


class GateAccessRequestListResponse(BaseModel):
    items: list[GateAccessRequestItem]


def _item_from_row(row: GateAccessRequest) -> GateAccessRequestItem:
    cool = row.cool_requested_at.isoformat() if row.cool_requested_at is not None else None
    return GateAccessRequestItem(
        id=row.id,
        telegram_user_id=row.telegram_user_id,
        username=row.username,
        first_name=row.first_name,
        last_name=row.last_name,
        photo_url=row.photo_url,
        language_code=row.language_code,
        cool_requested_at=cool,
        created_at=row.created_at.isoformat(),
    )


@router.get(
    '/gate-access-requests',
    response_model=GateAccessRequestListResponse,
    summary='Pending gate access requests (developer only)',
)
async def list_gate_access_requests(
    _developer: RequireDeveloper,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> GateAccessRequestListResponse:
    rows = await ListPendingGateAccessRequestsService.build(db).execute()
    return GateAccessRequestListResponse(items=[_item_from_row(row) for row in rows])


@router.post(
    '/gate-access-requests/{gate_request_id}/approve',
    response_model=UserResponse,
    summary='Approve a gate access request (developer only)',
)
async def approve_gate_access_request(
    gate_request_id: UUID,
    _developer: RequireDeveloper,
    db: Annotated[AsyncSession, Depends(get_db)],
) -> UserResponse:
    service = ApproveGateAccessRequestService.build(db)
    try:
        user = await service.execute(gate_request_id)
    except ApproveGateAccessRequestService.GateAccessRequestNotFound:
        raise HTTPException(status_code=404, detail='gate request not found') from None
    return UserResponse.model_validate(user)
