from __future__ import annotations

import pytest

from services.text.spoiler_tokens import (
    PIPE_SPOILER_MARK,
    SpoilerTokenValidationError,
    migrate_legacy_spoiler_tokens,
    validate_spoiler_tokens,
)

_LEGACY_OPEN = '⟦S⟧'
_LEGACY_CLOSE = '⟦/S⟧'


def test_validate_spoiler_tokens_accepts_pipe_block() -> None:
    body = 'before ||secret|| after'
    assert validate_spoiler_tokens(body) == body


def test_validate_spoiler_tokens_rejects_legacy_markers() -> None:
    with pytest.raises(SpoilerTokenValidationError, match='legacy spoiler'):
        validate_spoiler_tokens(f'before {_LEGACY_OPEN}secret{_LEGACY_CLOSE} after')


def test_validate_spoiler_tokens_accepts_sequential_pipe_blocks() -> None:
    body = '||a|| and ||b||'
    assert validate_spoiler_tokens(body) == body


def test_validate_spoiler_tokens_rejects_unclosed_block() -> None:
    with pytest.raises(SpoilerTokenValidationError, match='unclosed'):
        validate_spoiler_tokens('||secret')


def test_validate_spoiler_tokens_rejects_invalid_pipe_blocks() -> None:
    with pytest.raises(SpoilerTokenValidationError):
        validate_spoiler_tokens('||outer ||inner||||')


def test_validate_spoiler_tokens_rejects_empty_pipe() -> None:
    with pytest.raises(SpoilerTokenValidationError, match='empty'):
        validate_spoiler_tokens('||||')


def test_migrate_legacy_spoiler_to_pipe() -> None:
    body = f'{_LEGACY_OPEN}secret{_LEGACY_CLOSE}'
    assert migrate_legacy_spoiler_tokens(body) == f'{PIPE_SPOILER_MARK}secret{PIPE_SPOILER_MARK}'


def test_migrate_canonicalizes_mixed_sequential() -> None:
    body = f'{_LEGACY_OPEN}a{_LEGACY_CLOSE} then ||b||'
    assert migrate_legacy_spoiler_tokens(body) == '||a|| then ||b||'
