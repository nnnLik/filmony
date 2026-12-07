"""SSRF-safe validation for outbound HTTP fetches of user-supplied URLs.

The backend must never fetch arbitrary URLs on behalf of a user: that opens blind
SSRF (internal scanners, cloud metadata, DNS rebinding). Use
:func:`assert_safe_outbound_url` before every outbound GET whose URL can be
influenced by client input.
"""

from __future__ import annotations

import asyncio
import ipaddress
import socket
from urllib.parse import urlparse

# Provider CDNs we legitimately fetch posters from (TMDB, Kinopoisk/Yandex, RAWG).
ALLOWED_POSTER_HOSTS: frozenset[str] = frozenset(
    {
        'image.tmdb.org',
        'avatars.mds.yandex.net',
        'kinopoiskapiunofficial.tech',
        'media.rawg.io',
    },
)

_ALLOWED_SCHEMES = frozenset({'http', 'https'})
_ALLOWED_PORTS = frozenset({80, 443})


class UnsafeOutboundUrlError(ValueError):
    """Raised when an outbound URL is not allowed (bad scheme/host/port/address)."""


def _is_blocked_ip(ip: ipaddress.IPv4Address | ipaddress.IPv6Address) -> bool:
    return (
        ip.is_private
        or ip.is_loopback
        or ip.is_link_local
        or ip.is_reserved
        or ip.is_multicast
        or ip.is_unspecified
    )


async def assert_safe_outbound_url(url: str, allowed_hosts: frozenset[str] | set[str]) -> None:
    """Validate ``url`` before an outbound fetch.

    Enforces an ``http(s)`` scheme, an allowlisted host, a standard port, and
    rejects any resolved address that points at a private/loopback/link-local/
    reserved/multicast/unspecified range (blocks ``169.254.169.254`` metadata and
    DNS-rebinding to internal IPs).
    """
    parsed = urlparse(url)
    if parsed.scheme not in _ALLOWED_SCHEMES:
        raise UnsafeOutboundUrlError('invalid url scheme')
    hostname = parsed.hostname
    if not hostname:
        raise UnsafeOutboundUrlError('invalid url host')
    if hostname.lower() not in allowed_hosts:
        raise UnsafeOutboundUrlError('host not allowed')
    port = parsed.port
    if port is not None and port not in _ALLOWED_PORTS:
        raise UnsafeOutboundUrlError('port not allowed')

    loop = asyncio.get_running_loop()
    try:
        infos = await loop.getaddrinfo(
            hostname,
            port or 443,
            type=socket.SOCK_STREAM,
        )
    except OSError as exc:
        raise UnsafeOutboundUrlError('host resolution failed') from exc
    if not infos:
        raise UnsafeOutboundUrlError('host resolution empty')
    for info in infos:
        address = info[4][0]
        try:
            ip = ipaddress.ip_address(address)
        except ValueError as exc:
            raise UnsafeOutboundUrlError('invalid resolved address') from exc
        if _is_blocked_ip(ip):
            raise UnsafeOutboundUrlError('private address blocked')
