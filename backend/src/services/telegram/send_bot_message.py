"""Send a plain-text DM via Telegram Bot API."""

from __future__ import annotations

import logging
import re
from dataclasses import dataclass
from typing import Self
from urllib.parse import urlparse

import httpx

from conf import settings
from integrations.telegram.bot_api_client import TelegramBotApiClient, TelegramSendMessageResult
from utils.outbound_url import (
    ALLOWED_POSTER_HOSTS,
    UnsafeOutboundUrlError,
    assert_safe_outbound_url,
)

logger = logging.getLogger(__name__)

_MAX_TELEGRAM_PHOTO_BYTES = 10 * 1024 * 1024
_MAX_POSTER_REDIRECTS = 2

# Некоторые CDN отдают постеры только «браузерному» UA; Telegram при URL-sendPhoto ходит со своего IP.
_POSTER_FETCH_USER_AGENT = (
    'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) '
    'Chrome/122.0.0.0 Safari/537.36'
)


def _sniff_image_content_type(body: bytes) -> str | None:
    """Определяет тип изображения по сигнатуре; отсекает HTML/JSON с кодом 200."""
    if len(body) < 12:
        return None
    if body.startswith(b'\xff\xd8\xff'):
        return 'image/jpeg'
    if body.startswith(b'\x89PNG\r\n\x1a\n'):
        return 'image/png'
    if body.startswith((b'GIF87a', b'GIF89a')):
        return 'image/gif'
    if body.startswith(b'RIFF') and body[8:12] == b'WEBP':
        return 'image/webp'
    return None


def _safe_photo_filename(url_path_tail: str) -> str:
    base = url_path_tail.strip() or 'poster.jpg'
    if len(base) > 120:
        base = 'poster.jpg'
    if not re.fullmatch(r'[A-Za-z0-9._-]+', base):
        return 'poster.jpg'
    return base


async def _fetch_poster_response(url: str) -> httpx.Response | None:
    """GET a poster URL with SSRF protection and manual, re-validated redirects."""
    current = url
    try:
        async with httpx.AsyncClient(
            timeout=35.0,
            follow_redirects=False,
            trust_env=False,
        ) as client:
            for _ in range(_MAX_POSTER_REDIRECTS + 1):
                await assert_safe_outbound_url(current, ALLOWED_POSTER_HOSTS)
                response = await client.get(
                    current,
                    headers={
                        'User-Agent': _POSTER_FETCH_USER_AGENT,
                        'Accept': 'image/avif,image/webp,image/apng,image/*,*/*;q=0.8',
                    },
                )
                if response.is_redirect:
                    location = response.headers.get('location')
                    if not location:
                        return None
                    current = str(response.url.join(location))
                    continue
                return response
    except UnsafeOutboundUrlError as exc:
        logger.warning('poster download blocked host=%s reason=%s', urlparse(url).netloc, exc)
        return None
    except Exception as exc:
        logger.warning('poster download failed host=%s err=%s', urlparse(url).netloc, exc)
        return None
    logger.warning('poster download too many redirects host=%s', urlparse(url).netloc)
    return None


async def _download_poster_bytes(url: str) -> tuple[bytes, str, str, str] | None:
    host = urlparse(url).netloc
    response = await _fetch_poster_response(url)
    if response is None:
        return None
    final_url = str(response.url)
    if urlparse(final_url).netloc != host:
        logger.info(
            'poster redirect resolved host=%s -> %s',
            host,
            urlparse(final_url).netloc,
        )
    if response.status_code != 200:
        logger.warning(
            'poster download bad status host=%s status=%s',
            host,
            response.status_code,
        )
        return None
    body = response.content
    if not body or len(body) > _MAX_TELEGRAM_PHOTO_BYTES:
        logger.warning(
            'poster download empty or too large host=%s bytes=%s',
            host,
            len(body) if body else 0,
        )
        return None
    sniffed = _sniff_image_content_type(body)
    if sniffed is None:
        head = body[:64]
        preview = head.decode('utf-8', errors='replace') if head.isascii() else head[:16].hex()
        logger.warning('poster download not image bytes host=%s head=%r', host, preview)
        return None
    path = urlparse(url).path.strip('/')
    raw_name = path.rsplit('/', 1)[-1] if path else 'poster.jpg'
    suffix_for_mime = {
        'image/jpeg': '.jpg',
        'image/png': '.png',
        'image/gif': '.gif',
        'image/webp': '.webp',
    }
    suffix = suffix_for_mime.get(sniffed, '.jpg')
    filename = _safe_photo_filename(raw_name)
    if not filename.lower().endswith(('.jpg', '.jpeg', '.png', '.gif', '.webp')):
        stem = filename.rsplit('.', 1)[0] if '.' in filename else filename
        filename = f'{stem}{suffix}' if stem else f'poster{suffix}'
    return body, filename, sniffed, final_url


def _telegram_chat_unavailable(payload: dict[str, object]) -> bool:
    if payload.get('ok'):
        return False
    desc = str(payload.get('description') or '').lower()
    code = int(payload.get('error_code') or 0)
    if code == 400 and ('chat not found' in desc or 'peer_id_invalid' in desc):
        return True
    if code != 403:
        return False
    markers = (
        "can't initiate conversation",
        'blocked by the user',
        'bot was blocked',
        'user is deactivated',
    )
    return any(m in desc for m in markers)


@dataclass
class SendTelegramBotMessageService:
    """Delivers a single outbound Bot API message to a user's Telegram chat.

    Product flows (friend requests, shared cards) call this with the recipient's
    ``telegram_user_id`` for outbound DMs.
    """

    _client: TelegramBotApiClient

    class TelegramBotMessageError(Exception):
        pass

    class TelegramChatUnavailable(TelegramBotMessageError):
        """User has no DM thread with the bot (no /start), blocked the bot, etc."""

        def __init__(self) -> None:
            super().__init__('telegram chat unavailable')

    class TelegramDeliveryFailed(TelegramBotMessageError):
        pass

    @classmethod
    def build(cls) -> Self:
        return cls(_client=TelegramBotApiClient(settings.telegram.bot_token))

    def _raise_for_telegram_result(
        self, result: TelegramSendMessageResult, *, default_err: str
    ) -> None:
        if result.ok:
            return
        payload = result.payload
        if _telegram_chat_unavailable(payload):
            raise self.TelegramChatUnavailable from None
        raise self.TelegramDeliveryFailed(str(payload.get('description') or default_err))

    async def execute(
        self,
        chat_id: int,
        text: str,
        *,
        parse_mode: str | None = None,
        reply_markup: dict[str, object] | None = None,
    ) -> None:
        try:
            result = await self._client.send_message(
                chat_id,
                text,
                parse_mode=parse_mode,
                reply_markup=reply_markup,
            )
        except Exception as e:
            raise self.TelegramDeliveryFailed('telegram transport error') from e

        self._raise_for_telegram_result(result, default_err='telegram send failed')

    async def send_photo_bytes(
        self,
        chat_id: int,
        photo_bytes: bytes,
        *,
        caption: str | None = None,
        filename: str = 'photo.jpg',
        content_type: str = 'image/jpeg',
        parse_mode: str | None = 'HTML',
    ) -> None:
        if not photo_bytes or len(photo_bytes) > _MAX_TELEGRAM_PHOTO_BYTES:
            raise self.TelegramDeliveryFailed('photo empty or too large')
        try:
            result = await self._client.send_photo_multipart(
                chat_id,
                photo_bytes,
                caption=caption,
                filename=filename,
                content_type=content_type,
                parse_mode=parse_mode if caption else None,
            )
        except Exception as e:
            raise self.TelegramDeliveryFailed('telegram transport error') from e
        self._raise_for_telegram_result(result, default_err='telegram sendPhoto failed')

    async def send_photo(
        self,
        chat_id: int,
        photo_url: str,
        caption: str,
        *,
        parse_mode: str | None = 'HTML',
    ) -> None:
        downloaded = await _download_poster_bytes(photo_url)
        resolved_public_url: str | None = None
        if downloaded is not None:
            photo_bytes, filename, content_type, resolved_public_url = downloaded
            try:
                mp = await self._client.send_photo_multipart(
                    chat_id,
                    photo_bytes,
                    caption=caption,
                    filename=filename,
                    content_type=content_type,
                    parse_mode=parse_mode,
                )
            except Exception as e:
                raise self.TelegramDeliveryFailed('telegram transport error') from e
            if mp.ok:
                return
            if _telegram_chat_unavailable(mp.payload):
                raise self.TelegramChatUnavailable from None
            logger.warning(
                'telegram sendPhoto multipart failed chat_id=%s err=%s',
                chat_id,
                mp.payload.get('description'),
            )

        url_for_telegram_fetch = resolved_public_url or photo_url
        try:
            result = await self._client.send_photo(
                chat_id, url_for_telegram_fetch, caption, parse_mode=parse_mode
            )
        except Exception as e:
            raise self.TelegramDeliveryFailed('telegram transport error') from e

        self._raise_for_telegram_result(result, default_err='telegram sendPhoto failed')

    async def send_document(
        self,
        chat_id: int,
        document_bytes: bytes,
        *,
        filename: str,
        content_type: str = 'text/csv',
        caption: str | None = None,
        parse_mode: str | None = None,
    ) -> None:
        try:
            result = await self._client.send_document_multipart(
                chat_id,
                document_bytes,
                filename=filename,
                content_type=content_type,
                caption=caption,
                parse_mode=parse_mode,
            )
        except Exception as e:
            raise self.TelegramDeliveryFailed('telegram transport error') from e
        self._raise_for_telegram_result(result, default_err='telegram sendDocument failed')
