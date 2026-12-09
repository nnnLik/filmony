from __future__ import annotations

from pydantic import BaseModel, ConfigDict


class DeveloperModeResponse(BaseModel):
    is_developer: bool
    enabled: bool

    model_config = ConfigDict(extra='forbid')


class DeveloperModeUpdateRequest(BaseModel):
    enabled: bool

    model_config = ConfigDict(extra='forbid')


class FeatureFlagsResponse(BaseModel):
    flags: dict[str, bool]
    developer_mode: bool

    model_config = ConfigDict(extra='forbid')
