from __future__ import annotations

import datetime as dt
from enum import StrEnum

from sqlalchemy import (
    DateTime,
    Index,
    Integer,
    Numeric,
    SmallInteger,
    String,
    Text,
    text,
)
from sqlalchemy import (
    Enum as SAEnum,
)
from sqlalchemy.orm import Mapped, mapped_column

from .base import Base


class AchievementKind(StrEnum):
    collection = 'collection'
    milestone = 'milestone'
    marathon = 'marathon'


class Achievement(Base):
    """Catalog row for an achievement (collection completion, milestone tier, or marathon tier)."""

    slug: Mapped[str] = mapped_column(String(64), unique=True, nullable=False, index=True)
    kind: Mapped[AchievementKind] = mapped_column(
        SAEnum(AchievementKind, native_enum=False, length=16),
        nullable=False,
        server_default=AchievementKind.collection.value,
        index=True,
    )
    family_slug: Mapped[str | None] = mapped_column(String(64), nullable=True, index=True)
    tier: Mapped[int | None] = mapped_column(SmallInteger, nullable=True)
    target_value: Mapped[int | None] = mapped_column(Integer, nullable=True)
    progress_metric: Mapped[str | None] = mapped_column(String(64), nullable=True)
    sort_order: Mapped[int] = mapped_column(Integer, nullable=False, server_default='0')
    collection_slug: Mapped[str | None] = mapped_column(String(64), nullable=True, index=True)
    title: Mapped[str] = mapped_column(String(255), nullable=False)
    description: Mapped[str | None] = mapped_column(Text, nullable=True)
    icon_key: Mapped[str | None] = mapped_column(String(64), nullable=True)
    holders_count: Mapped[int] = mapped_column(Integer, nullable=False, server_default='0')
    eligible_users_count: Mapped[int] = mapped_column(Integer, nullable=False, server_default='0')
    rarity_percent: Mapped[float | None] = mapped_column(Numeric(8, 4), nullable=True)
    rarity_calculated_at: Mapped[dt.datetime | None] = mapped_column(
        DateTime(timezone=True),
        nullable=True,
    )

    __table_args__ = (
        Index(
            'uq_achievement_collection_slug_partial',
            'collection_slug',
            unique=True,
            postgresql_where=text('collection_slug IS NOT NULL'),
        ),
    )
