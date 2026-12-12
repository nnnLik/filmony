from typing import Literal
from uuid import UUID

from pydantic import AliasChoices, BaseModel, Field


class TelegramAuthRequest(BaseModel):
    init_data: str = Field(
        validation_alias=AliasChoices('initData', 'init_data'),
        serialization_alias='initData',
        max_length=8192,
    )

    model_config = {'populate_by_name': True}


class TelegramWidgetAuthRequest(BaseModel):
    id: int
    auth_date: int
    hash: str = Field(max_length=128)
    first_name: str | None = Field(default=None, max_length=256)
    last_name: str | None = Field(default=None, max_length=256)
    username: str | None = Field(default=None, max_length=256)
    photo_url: str | None = Field(default=None, max_length=2048)


class UserResponse(BaseModel):
    id: UUID
    telegram_user_id: int
    username: str | None
    first_name: str | None
    last_name: str | None
    photo_url: str | None
    language_code: str | None

    model_config = {'from_attributes': True}


class TelegramAuthResponse(BaseModel):
    account_kind: Literal['member', 'gate_pending']
    access_token: str
    id: UUID | None = None
    gate_request_id: UUID | None = None
    telegram_user_id: int
    username: str | None = None
    first_name: str | None = None
    last_name: str | None = None
    photo_url: str | None = None
    language_code: str | None = None
