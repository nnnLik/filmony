from __future__ import annotations

LEGACY_REACTION_MARKERS = ('⟦r', '[[r')
LEGACY_SPOILER_MARKERS = ('⟦S⟧', '⟦/S⟧')


class LegacyMarkupNotAllowedError(ValueError):
    """Stored or submitted text still uses deprecated reaction/spoiler markers."""


def text_contains_legacy_markup(body: str) -> bool:
    return text_contains_legacy_reaction_markup(body) or text_contains_legacy_spoiler_markup(body)


def text_contains_legacy_reaction_markup(body: str) -> bool:
    return any(marker in body for marker in LEGACY_REACTION_MARKERS)


def text_contains_legacy_spoiler_markup(body: str) -> bool:
    return any(marker in body for marker in LEGACY_SPOILER_MARKERS)


def assert_no_legacy_markup(body: str) -> None:
    if text_contains_legacy_reaction_markup(body):
        raise LegacyMarkupNotAllowedError('legacy reaction markup is not supported')
    if text_contains_legacy_spoiler_markup(body):
        raise LegacyMarkupNotAllowedError('legacy spoiler markup is not supported')
