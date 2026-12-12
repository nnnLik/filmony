"""Thin HTTP client for Telegram Bot API — infrastructure only."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any

import httpx


def _telegram_payload_from_response(response: httpx.Response) -> dict[str, Any]:
    try:
        body = response.json()
    except Exception:
        body = {
            'ok': False,
            'description': response.text[:500] if response.text else 'invalid json',
        }
    if not isinstance(body, dict):
        return {'ok': False, 'description': 'unexpected telegram response shape'}
    return body


@dataclass(frozen=True, slots=True)
class TelegramSendMessageResult:
    ok: bool
    payload: dict[str, Any]


class TelegramBotApiClient:
    """POST sendMessage / sendPhoto / sendDocument; maps JSON body regardless of HTTP status (Telegram uses 200 + ok:false)."""

    def __init__(self, bot_token: str) -> None:
        self._token = bot_token

    async def send_message(
        self,
        chat_id: int,
        text: str,
        *,
        parse_mode: str | None = None,
        reply_markup: dict[str, object] | None = None,
    ) -> TelegramSendMessageResult:
        url = f'https://api.telegram.org/bot{self._token}/sendMessage'
        payload: dict[str, object] = {'chat_id': chat_id, 'text': text}
        if parse_mode:
            payload['parse_mode'] = parse_mode
        if reply_markup is not None:
            payload['reply_markup'] = reply_markup
        return await self._post_json(url, payload)

    async def send_photo(
        self,
        chat_id: int,
        photo: str,
        caption: str,
        *,
        parse_mode: str | None = None,
    ) -> TelegramSendMessageResult:
        url = f'https://api.telegram.org/bot{self._token}/sendPhoto'
        payload: dict[str, object] = {'chat_id': chat_id, 'photo': photo, 'caption': caption}
        if parse_mode:
            payload['parse_mode'] = parse_mode
        return await self._post_json(url, payload)

    async def send_photo_multipart(
        self,
        chat_id: int,
        photo_bytes: bytes,
        *,
        caption: str | None = None,
        filename: str = 'poster.jpg',
        content_type: str = 'image/jpeg',
        parse_mode: str | None = None,
    ) -> TelegramSendMessageResult:
        """Отправка локальных байтов изображения (Telegram не тянет внешний URL сам)."""
        url = f'https://api.telegram.org/bot{self._token}/sendPhoto'
        files = {'photo': (filename, photo_bytes, content_type)}
        data: dict[str, str] = {'chat_id': str(chat_id)}
        if caption is not None and caption != '':
            data['caption'] = caption
        if parse_mode:
            data['parse_mode'] = parse_mode
        async with httpx.AsyncClient(timeout=45.0) as client:
            response = await client.post(url, data=data, files=files)
        payload = _telegram_payload_from_response(response)
        return TelegramSendMessageResult(ok=bool(payload.get('ok')), payload=payload)

    async def send_document_multipart(
        self,
        chat_id: int,
        document_bytes: bytes,
        *,
        filename: str = 'export.csv',
        content_type: str = 'text/csv',
        caption: str | None = None,
        parse_mode: str | None = None,
    ) -> TelegramSendMessageResult:
        """Upload a file blob as a Telegram document."""
        url = f'https://api.telegram.org/bot{self._token}/sendDocument'
        files = {'document': (filename, document_bytes, content_type)}
        data: dict[str, str] = {'chat_id': str(chat_id)}
        if caption is not None:
            data['caption'] = caption
        if parse_mode:
            data['parse_mode'] = parse_mode
        async with httpx.AsyncClient(timeout=120.0) as client:
            response = await client.post(url, data=data, files=files)
        payload = _telegram_payload_from_response(response)
        return TelegramSendMessageResult(ok=bool(payload.get('ok')), payload=payload)

    async def get_user_profile_photos(self, user_id: int) -> TelegramSendMessageResult:
        url = f'https://api.telegram.org/bot{self._token}/getUserProfilePhotos'
        return await self._post_json(url, {'user_id': user_id, 'limit': 1})

    async def get_file(self, file_id: str) -> TelegramSendMessageResult:
        url = f'https://api.telegram.org/bot{self._token}/getFile'
        return await self._post_json(url, {'file_id': file_id})

    async def download_file(self, file_path: str) -> bytes | None:
        """Download a file_path from getFile. The bot token stays on this request."""
        safe = file_path.strip().lstrip('/')
        if safe == '' or '..' in safe.split('/'):
            return None
        url = f'https://api.telegram.org/file/bot{self._token}/{safe}'
        async with httpx.AsyncClient(timeout=30.0) as client:
            response = await client.get(url)
        if response.status_code != 200 or not response.content:
            return None
        return response.content

    async def _post_json(self, url: str, payload: dict[str, object]) -> TelegramSendMessageResult:
        async with httpx.AsyncClient(timeout=45.0) as client:
            response = await client.post(url, json=payload)
        body = _telegram_payload_from_response(response)
        return TelegramSendMessageResult(ok=bool(body.get('ok')), payload=body)
