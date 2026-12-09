from __future__ import annotations

import datetime as dt
from uuid import UUID

from sqlalchemy import DateTime, ForeignKey, Uuid, false, func
from sqlalchemy.orm import Mapped, mapped_column

from .base import Base


class UserDeveloperMode(Base):
    """Server-side developer mode toggle for an allowlisted Telegram user.

    One row per user; ``user_id`` is unique. The integer ``id`` primary key comes
    from ``Base`` and is unused by the domain.
    """

    user_id: Mapped[UUID] = mapped_column(
        Uuid(as_uuid=True),
        ForeignKey('user.id', ondelete='CASCADE'),
        unique=True,
        nullable=False,
        index=True,
    )
    enabled: Mapped[bool] = mapped_column(nullable=False, server_default=false())
    updated_at: Mapped[dt.datetime] = mapped_column(
        DateTime(timezone=True),
        server_default=func.now(),
        onupdate=func.now(),
        nullable=False,
    )
