"""Redact Telegram bot tokens from log records and exception messages.

The Bot API token is embedded in request URLs (``/bot<token>/method``). ``httpx``
exceptions and tracebacks can therefore leak it into logs or an error tracker.
Install :func:`install_bot_token_redaction` once at startup.
"""

from __future__ import annotations

import logging
import re

_BOT_TOKEN_RE = re.compile(r'bot\d+:[A-Za-z0-9_-]+')


def redact_bot_token(text: str) -> str:
    return _BOT_TOKEN_RE.sub('bot<redacted>', text)


class _BotTokenRedactionFilter(logging.Filter):
    def filter(self, record: logging.LogRecord) -> bool:
        if isinstance(record.msg, str):
            record.msg = redact_bot_token(record.msg)
        if record.args:
            record.args = tuple(
                redact_bot_token(arg) if isinstance(arg, str) else arg for arg in record.args
            )
        return True


def install_bot_token_redaction() -> None:
    """Attach the redaction filter to the root logger handlers (idempotent)."""
    for handler in logging.getLogger().handlers:
        if not any(isinstance(f, _BotTokenRedactionFilter) for f in handler.filters):
            handler.addFilter(_BotTokenRedactionFilter())
