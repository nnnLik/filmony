from __future__ import annotations

import re
from urllib.parse import urlparse


class KinopoiskUrlParseError(Exception):
    pass


_KP_TITLE_ID_PATTERN = re.compile(r'/(?:film|series)/(\d+)(?:/|$)')
_KP_ALLOWED_HOSTS = frozenset({'kinopoisk.ru', 'www.kinopoisk.ru', 'm.kinopoisk.ru'})


def parse_kinopoisk_film_id(url: str) -> int:
    value = url.strip()
    if value == '':
        raise KinopoiskUrlParseError('empty url')

    parsed = urlparse(value)
    host = parsed.netloc.lower()
    if host not in _KP_ALLOWED_HOSTS:
        raise KinopoiskUrlParseError('url must be from kinopoisk.ru')

    match = _KP_TITLE_ID_PATTERN.search(parsed.path)
    if match is None:
        raise KinopoiskUrlParseError('kinopoisk id was not found in url')
    return int(match.group(1))
