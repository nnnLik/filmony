from __future__ import annotations

import datetime as dt
from typing import Any

from pydantic import BaseModel, ConfigDict, Field, field_validator

from models.achievement import AchievementKind
from models.user_achievement_pin import MAX_ACHIEVEMENT_PINS
from services.achievements.compare_user_achievements import (
    AchievementComparisonDTO,
    ComparedAchievementDTO,
)
from services.achievements.get_rarest_achievement import RarestAchievementDTO
from services.achievements.list_pinned_achievements import PinnedAchievementDTO
from services.achievements.list_user_achievements import UserAchievementItemDTO


class AchievementItemResponse(BaseModel):
    slug: str
    kind: AchievementKind
    family_slug: str | None = None
    tier: int | None = None
    title: str
    description: str | None = None
    icon_key: str | None = None
    collection_slug: str | None = None
    target_value: int | None = None
    progress_current: int | None = None
    progress_target: int | None = None
    progress_percent: float | None = None
    unlocked: bool
    unlocked_at: dt.datetime | None = None
    unlock_context: dict[str, Any] | None = None
    holders_count: int
    eligible_users_count: int
    rarity_percent: float | None = None
    rarity_tier: str | None = None
    rarity_calculated_at: dt.datetime | None = None
    is_pinned: bool
    pin_slot_index: int | None = None
    sort_order: int = 0

    model_config = ConfigDict(extra='forbid')


class MyAchievementsListResponse(BaseModel):
    items: list[AchievementItemResponse] = Field(default_factory=list)

    model_config = ConfigDict(extra='forbid')


class SetAchievementPinsRequest(BaseModel):
    achievement_slugs: list[str] = Field(default_factory=list, max_length=MAX_ACHIEVEMENT_PINS)

    model_config = ConfigDict(extra='forbid')

    @field_validator('achievement_slugs')
    @classmethod
    def _validate_slugs(cls, value: list[str]) -> list[str]:
        if len(value) > MAX_ACHIEVEMENT_PINS:
            raise ValueError(f'max {MAX_ACHIEVEMENT_PINS} achievement pins allowed')
        return value


class PinnedAchievementResponse(BaseModel):
    slug: str
    kind: AchievementKind
    family_slug: str | None = None
    tier: int | None = None
    title: str
    description: str | None = None
    icon_key: str | None = None
    collection_slug: str | None = None
    unlocked_at: dt.datetime
    unlock_context: dict[str, Any] | None = None
    holders_count: int
    eligible_users_count: int
    rarity_percent: float | None = None
    rarity_tier: str | None = None
    rarity_calculated_at: dt.datetime | None = None
    slot_index: int

    model_config = ConfigDict(extra='forbid')


class RarestAchievementResponse(BaseModel):
    slug: str
    kind: AchievementKind
    family_slug: str | None = None
    tier: int | None = None
    title: str
    description: str | None = None
    icon_key: str | None = None
    collection_slug: str | None = None
    unlocked_at: dt.datetime
    unlock_context: dict[str, Any] | None = None
    holders_count: int
    eligible_users_count: int
    rarity_percent: float | None = None
    rarity_tier: str | None = None
    rarity_calculated_at: dt.datetime | None = None

    model_config = ConfigDict(extra='forbid')


class ComparedAchievementResponse(BaseModel):
    slug: str
    kind: AchievementKind
    title: str
    description: str | None = None
    icon_key: str | None = None
    unlocked_at: dt.datetime
    unlock_context: dict[str, Any] | None = None
    holders_count: int
    eligible_users_count: int
    rarity_percent: float | None = None
    rarity_tier: str | None = None

    model_config = ConfigDict(extra='forbid')


class AchievementComparisonResponse(BaseModel):
    shared: list[ComparedAchievementResponse] = Field(default_factory=list)
    only_viewer: list[ComparedAchievementResponse] = Field(default_factory=list)
    only_target: list[ComparedAchievementResponse] = Field(default_factory=list)

    model_config = ConfigDict(extra='forbid')


class ShareAchievementResponse(BaseModel):
    feed_post_id: int

    model_config = ConfigDict(extra='forbid')


def build_achievement_item_response(dto: UserAchievementItemDTO) -> AchievementItemResponse:
    return AchievementItemResponse(
        slug=dto.slug,
        kind=dto.kind,
        family_slug=dto.family_slug,
        tier=dto.tier,
        title=dto.title,
        description=dto.description,
        icon_key=dto.icon_key,
        collection_slug=dto.collection_slug,
        target_value=dto.target_value,
        progress_current=dto.progress_current,
        progress_target=dto.progress_target,
        progress_percent=dto.progress_percent,
        unlocked=dto.unlocked,
        unlocked_at=dto.unlocked_at,
        unlock_context=dto.unlock_context,
        holders_count=dto.holders_count,
        eligible_users_count=dto.eligible_users_count,
        rarity_percent=dto.rarity_percent,
        rarity_tier=dto.rarity_tier,
        rarity_calculated_at=dto.rarity_calculated_at,
        is_pinned=dto.is_pinned,
        pin_slot_index=dto.pin_slot_index,
        sort_order=dto.sort_order,
    )


def build_my_achievements_list_response(
    items: list[UserAchievementItemDTO],
) -> MyAchievementsListResponse:
    return MyAchievementsListResponse(
        items=[build_achievement_item_response(item) for item in items],
    )


def build_pinned_achievement_response(dto: PinnedAchievementDTO) -> PinnedAchievementResponse:
    return PinnedAchievementResponse(
        slug=dto.slug,
        kind=dto.kind,
        family_slug=dto.family_slug,
        tier=dto.tier,
        title=dto.title,
        description=dto.description,
        icon_key=dto.icon_key,
        collection_slug=dto.collection_slug,
        unlocked_at=dto.unlocked_at,
        unlock_context=dto.unlock_context,
        holders_count=dto.holders_count,
        eligible_users_count=dto.eligible_users_count,
        rarity_percent=dto.rarity_percent,
        rarity_tier=dto.rarity_tier,
        rarity_calculated_at=dto.rarity_calculated_at,
        slot_index=dto.slot_index,
    )


def build_rarest_achievement_response(
    dto: RarestAchievementDTO,
) -> RarestAchievementResponse:
    return RarestAchievementResponse(
        slug=dto.slug,
        kind=dto.kind,
        family_slug=dto.family_slug,
        tier=dto.tier,
        title=dto.title,
        description=dto.description,
        icon_key=dto.icon_key,
        collection_slug=dto.collection_slug,
        unlocked_at=dto.unlocked_at,
        unlock_context=dto.unlock_context,
        holders_count=dto.holders_count,
        eligible_users_count=dto.eligible_users_count,
        rarity_percent=dto.rarity_percent,
        rarity_tier=dto.rarity_tier,
        rarity_calculated_at=dto.rarity_calculated_at,
    )


def _compared_to_response(dto: ComparedAchievementDTO) -> ComparedAchievementResponse:
    return ComparedAchievementResponse(
        slug=dto.slug,
        kind=dto.kind,
        title=dto.title,
        description=dto.description,
        icon_key=dto.icon_key,
        unlocked_at=dto.unlocked_at,
        unlock_context=dto.unlock_context,
        holders_count=dto.holders_count,
        eligible_users_count=dto.eligible_users_count,
        rarity_percent=dto.rarity_percent,
        rarity_tier=dto.rarity_tier,
    )


def build_achievement_comparison_response(
    dto: AchievementComparisonDTO,
) -> AchievementComparisonResponse:
    return AchievementComparisonResponse(
        shared=[_compared_to_response(item) for item in dto.shared],
        only_viewer=[_compared_to_response(item) for item in dto.only_viewer],
        only_target=[_compared_to_response(item) for item in dto.only_target],
    )
