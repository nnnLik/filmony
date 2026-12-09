from __future__ import annotations

from typing import Any

from pydantic import BaseModel, ConfigDict, Field


class YearRecapResponse(BaseModel):
    year: int
    is_final: bool
    is_hidden: bool
    payload: dict[str, Any]

    model_config = ConfigDict(extra='forbid')


class YearRecapVisibilityRequest(BaseModel):
    hidden: bool

    model_config = ConfigDict(extra='forbid')


class YearRecapVisibilityResponse(BaseModel):
    year: int
    is_hidden: bool

    model_config = ConfigDict(extra='forbid')


class YearRecapBannerResponse(BaseModel):
    year: int
    archetype_title: str
    top_film_title: str | None = None
    top_film_rating: float | None = None
    is_final: bool

    model_config = ConfigDict(extra='forbid')


class YearRecapBannerListResponse(BaseModel):
    items: list[YearRecapBannerResponse] = Field(default_factory=list)

    model_config = ConfigDict(extra='forbid')
