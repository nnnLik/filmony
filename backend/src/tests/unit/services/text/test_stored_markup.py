from __future__ import annotations

import pytest

SPOILER_OPEN = '⟦S⟧'
SPOILER_CLOSE = '⟦/S⟧'
from services.text.stored_markup import (
    StoredMarkupMigrationError,
    canonicalize_stored_markup,
)

PIPE = '||'


def test_canonicalize_stored_markup_rewrites_legacy_reaction_and_spoiler() -> None:
    body = f'вау ⟦r12⟧ {SPOILER_OPEN}секрет{SPOILER_CLOSE}'
    out = canonicalize_stored_markup(
        body,
        id_to_shortcode={12: 'gasp'},
        known_shortcodes={'gasp'},
    )
    assert out == f'вау :gasp: {PIPE}секрет{PIPE}'


def test_canonicalize_stored_markup_idempotent() -> None:
    body = 'вау :gasp: ||x||'
    out = canonicalize_stored_markup(
        body,
        id_to_shortcode={12: 'gasp'},
        known_shortcodes={'gasp'},
    )
    assert out == body


def test_canonicalize_stored_markup_unknown_legacy_reaction_raises() -> None:
    with pytest.raises(StoredMarkupMigrationError, match='unknown legacy reaction'):
        canonicalize_stored_markup(
            '⟦r99⟧',
            id_to_shortcode={12: 'gasp'},
            known_shortcodes={'gasp'},
        )


def test_canonicalize_stored_markup_propagates_spoiler_validation() -> None:
    with pytest.raises(StoredMarkupMigrationError):
        canonicalize_stored_markup(
            f'{SPOILER_OPEN}open only',
            id_to_shortcode={},
            known_shortcodes=set(),
        )
