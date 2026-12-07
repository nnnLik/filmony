import pytest
from fastapi import HTTPException
from starlette.requests import Request

from deps.auth import _assert_cookie_mutation_allowed


def _request(method: str, headers: dict[str, str]) -> Request:
    raw = [(k.lower().encode(), v.encode()) for k, v in headers.items()]
    scope = {'type': 'http', 'method': method, 'headers': raw}
    return Request(scope)


def test_safe_methods_always_allowed() -> None:
    _assert_cookie_mutation_allowed(_request('GET', {'origin': 'https://evil.example'}))


def test_rejects_cross_site_fetch_metadata() -> None:
    with pytest.raises(HTTPException) as exc:
        _assert_cookie_mutation_allowed(_request('POST', {'sec-fetch-site': 'cross-site'}))
    assert exc.value.status_code == 403


def test_rejects_foreign_origin() -> None:
    with pytest.raises(HTTPException) as exc:
        _assert_cookie_mutation_allowed(_request('POST', {'origin': 'https://evil.example'}))
    assert exc.value.status_code == 403


def test_allows_same_origin() -> None:
    _assert_cookie_mutation_allowed(
        _request('POST', {'sec-fetch-site': 'same-origin', 'origin': 'http://localhost:5173'})
    )


def test_allows_when_no_origin_headers() -> None:
    # Non-browser clients (Bearer flow) send neither header.
    _assert_cookie_mutation_allowed(_request('POST', {}))
