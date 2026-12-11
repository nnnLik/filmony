"""Per-user tweaks when the default persona rank is a poor product fit.

Scores stay the same; we only skip disallowed persona keys or replace the title.
"""

from __future__ import annotations

from uuid import UUID

# Product: archive tied with generous ratings; prefer the generous title on screen.
VALERYIA_ZHYTKEVICH_USER_ID = UUID('3b730f8d-cc8a-4aea-a52d-bc1fe908cddf')

SKIP_PERSONA_KEYS_BY_USER: dict[UUID, frozenset[str]] = {
    VALERYIA_ZHYTKEVICH_USER_ID: frozenset({'archive_detective'}),
}

# Optional fixed title (theme still comes from the chosen persona).
CUSTOM_TITLE_BY_USER_YEAR: dict[tuple[UUID, int], str] = {
    (VALERYIA_ZHYTKEVICH_USER_ID, 2026): 'Куратор радостного проката',
}


def skipped_persona_keys(user_id: UUID) -> frozenset[str]:
    return SKIP_PERSONA_KEYS_BY_USER.get(user_id, frozenset())


def custom_title(user_id: UUID, year: int) -> str | None:
    return CUSTOM_TITLE_BY_USER_YEAR.get((user_id, year))
