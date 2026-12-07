"""Scheme/host validation for user-supplied image and source URLs.

Client-provided URLs end up in ``<img src>`` and links. Accepting ``javascript:``,
``data:``, ``file:`` or arbitrary external hosts enables tracking pixels, content
spoofing, and future XSS. Only our own media proxy paths and an allowlist of
provider image CDNs are accepted.
"""

from __future__ import annotations

from urllib.parse import urlparse

# Provider image CDNs (TMDB, Kinopoisk/Yandex, RAWG, YouTube thumbnails).
ALLOWED_IMAGE_HOSTS: frozenset[str] = frozenset(
    {
        'image.tmdb.org',
        'avatars.mds.yandex.net',
        'kinopoiskapiunofficial.tech',
        'media.rawg.io',
        'img.youtube.com',
        'i.ytimg.com',
    },
)

# Our own media proxy prefixes (relative paths served by this API).
_OWN_MEDIA_PREFIXES = (
    '/api/cards/media/',
    '/api/feed-posts/media/',
    '/api/users/avatar-media/',
)


class UnsafeUrlError(ValueError):
    pass


def _is_own_media_path(value: str) -> bool:
    return value.startswith(_OWN_MEDIA_PREFIXES)


def normalize_image_url(raw: str | None, *, max_length: int = 2048) -> str | None:
    """Return a safe image URL (own media path or allowlisted https host) or raise."""
    if raw is None:
        return None
    s = raw.strip()
    if s == '':
        return None
    if len(s) > max_length:
        raise UnsafeUrlError(f'url max length is {max_length}')
    if _is_own_media_path(s):
        return s
    parsed = urlparse(s)
    if parsed.scheme != 'https' or not parsed.hostname:
        raise UnsafeUrlError('image url must be https or an internal media path')
    if parsed.hostname.lower() not in ALLOWED_IMAGE_HOSTS:
        raise UnsafeUrlError('image host not allowed')
    return s


def normalize_source_url(raw: str | None, *, max_length: int = 2048) -> str | None:
    """Return a safe ``http(s)`` source URL (e.g. Kinopoisk/YouTube page) or raise."""
    if raw is None:
        return None
    s = raw.strip()
    if s == '':
        return None
    if len(s) > max_length:
        raise UnsafeUrlError(f'url max length is {max_length}')
    parsed = urlparse(s)
    if parsed.scheme not in {'http', 'https'} or not parsed.hostname:
        raise UnsafeUrlError('source url must be http(s)')
    return s
