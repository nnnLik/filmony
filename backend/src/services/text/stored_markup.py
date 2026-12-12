from __future__ import annotations

from services.text.markup_format import (
    text_contains_legacy_reaction_markup,
    text_contains_legacy_spoiler_markup,
)
from services.text.reaction_shortcodes import (
    UnknownReactionTokenError,
    migrate_legacy_reaction_tokens,
)
from services.text.spoiler_tokens import (
    SpoilerTokenValidationError,
    migrate_legacy_spoiler_tokens,
)


class StoredMarkupMigrationError(ValueError):
    """Row text cannot be migrated to canonical markup."""


def canonicalize_stored_markup(
    body: str,
    *,
    id_to_shortcode: dict[int, str],
    known_shortcodes: set[str],
) -> str:
    """Rewrite legacy reaction/spoiler markers to `:shortcode:` and `||…||` for DB backfill."""
    text = body
    if text_contains_legacy_reaction_markup(text) or ':' in text:
        try:
            text = migrate_legacy_reaction_tokens(
                text,
                id_to_shortcode=id_to_shortcode,
                known_shortcodes=known_shortcodes,
            )
        except UnknownReactionTokenError as e:
            raise StoredMarkupMigrationError('unknown legacy reaction id') from e
    if text_contains_legacy_spoiler_markup(text) or '||' in text:
        try:
            text = migrate_legacy_spoiler_tokens(text)
        except SpoilerTokenValidationError as e:
            raise StoredMarkupMigrationError(str(e)) from e
    return text
