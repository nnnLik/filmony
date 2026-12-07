import ipaddress
import socket

import pytest

from utils.outbound_url import (
    ALLOWED_POSTER_HOSTS,
    UnsafeOutboundUrlError,
    assert_safe_outbound_url,
)


class _FakeLoop:
    def __init__(self, address: str) -> None:
        self._address = address

    async def getaddrinfo(self, host, port, *, type=None):  # noqa: ARG002
        return [(socket.AF_INET, socket.SOCK_STREAM, 6, '', (self._address, port))]


def _patch_getaddrinfo(monkeypatch: pytest.MonkeyPatch, address: str) -> None:
    monkeypatch.setattr('asyncio.get_running_loop', lambda: _FakeLoop(address))


@pytest.mark.asyncio
async def test_allows_allowlisted_public_host(monkeypatch: pytest.MonkeyPatch) -> None:
    _patch_getaddrinfo(monkeypatch, '93.184.216.34')
    await assert_safe_outbound_url('https://image.tmdb.org/t/p/w500/x.jpg', ALLOWED_POSTER_HOSTS)


@pytest.mark.asyncio
async def test_rejects_non_allowlisted_host() -> None:
    with pytest.raises(UnsafeOutboundUrlError, match='host not allowed'):
        await assert_safe_outbound_url('https://evil.example/x.jpg', ALLOWED_POSTER_HOSTS)


@pytest.mark.asyncio
async def test_rejects_non_http_scheme() -> None:
    with pytest.raises(UnsafeOutboundUrlError, match='scheme'):
        await assert_safe_outbound_url('file:///etc/passwd', ALLOWED_POSTER_HOSTS)


@pytest.mark.asyncio
async def test_rejects_non_standard_port() -> None:
    with pytest.raises(UnsafeOutboundUrlError, match='port'):
        await assert_safe_outbound_url('https://image.tmdb.org:8443/x.jpg', ALLOWED_POSTER_HOSTS)


@pytest.mark.asyncio
@pytest.mark.parametrize(
    'address',
    ['127.0.0.1', '169.254.169.254', '10.0.0.5', '192.168.1.1', '::1'],
)
async def test_rejects_private_and_metadata_addresses(
    monkeypatch: pytest.MonkeyPatch, address: str
) -> None:
    _patch_getaddrinfo(monkeypatch, address)
    with pytest.raises(UnsafeOutboundUrlError, match='private address blocked'):
        await assert_safe_outbound_url('https://image.tmdb.org/x.jpg', ALLOWED_POSTER_HOSTS)


def test_blocked_ip_classification() -> None:
    for raw in ('127.0.0.1', '169.254.169.254', '10.1.2.3', '172.16.0.1', '0.0.0.0'):
        ip = ipaddress.ip_address(raw)
        assert ip.is_private or ip.is_loopback or ip.is_link_local or ip.is_unspecified
