"""Security response headers applied to every API response."""

from __future__ import annotations

from starlette.middleware.base import BaseHTTPMiddleware, RequestResponseEndpoint
from starlette.requests import Request
from starlette.responses import Response

_SECURITY_HEADERS: dict[str, str] = {
    'X-Content-Type-Options': 'nosniff',
    'Referrer-Policy': 'strict-origin-when-cross-origin',
    'X-Frame-Options': 'DENY',
    'Permissions-Policy': 'camera=(), microphone=(), geolocation=()',
    'Cross-Origin-Resource-Policy': 'same-site',
}

_HSTS_HEADER = ('Strict-Transport-Security', 'max-age=31536000; includeSubDomains')


class SecurityHeadersMiddleware(BaseHTTPMiddleware):
    """Adds defense-in-depth headers; HSTS only when serving over HTTPS (prod)."""

    def __init__(self, app, *, enable_hsts: bool) -> None:
        super().__init__(app)
        self._enable_hsts = enable_hsts

    async def dispatch(self, request: Request, call_next: RequestResponseEndpoint) -> Response:
        response = await call_next(request)
        for name, value in _SECURITY_HEADERS.items():
            response.headers.setdefault(name, value)
        if self._enable_hsts:
            response.headers.setdefault(*_HSTS_HEADER)
        return response
