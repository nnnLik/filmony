from __future__ import annotations

import time
from uuid import UUID

import jwt

from conf import settings


class IssueGateSessionJwtService:
    """Create a signed JWT for a pending gate access request."""

    def execute(self, gate_request_id: UUID) -> str:
        now = int(time.time())
        return jwt.encode(
            {
                'sub': str(gate_request_id),
                'typ': 'gate_session',
                'iat': now,
                'exp': now + settings.auth_jwt.session_max_age_seconds,
            },
            settings.auth_jwt.jwt_secret,
            algorithm='HS256',
        )
