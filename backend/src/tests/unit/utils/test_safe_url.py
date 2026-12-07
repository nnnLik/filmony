import pytest

from utils.safe_url import UnsafeUrlError, normalize_image_url, normalize_source_url


@pytest.mark.parametrize(
    'url',
    [
        'https://image.tmdb.org/t/p/w500/x.jpg',
        'https://avatars.mds.yandex.net/get-kinopoisk-image/1/x.jpg',
        '/api/cards/media/user_media/user_card_covers/x.jpg',
        '/api/feed-posts/media/user_media/feed_posts/x.jpg',
    ],
)
def test_normalize_image_url_accepts_safe(url: str) -> None:
    assert normalize_image_url(url) == url


@pytest.mark.parametrize(
    'url',
    [
        'javascript:alert(1)',
        'data:image/png;base64,AAAA',
        'file:///etc/passwd',
        'http://image.tmdb.org/x.jpg',
        'https://evil.example/x.jpg',
        '//evil.example/x.jpg',
    ],
)
def test_normalize_image_url_rejects_unsafe(url: str) -> None:
    with pytest.raises(UnsafeUrlError):
        normalize_image_url(url)


def test_normalize_image_url_allows_empty() -> None:
    assert normalize_image_url(None) is None
    assert normalize_image_url('   ') is None


def test_normalize_image_url_rejects_oversized() -> None:
    with pytest.raises(UnsafeUrlError, match='max length'):
        normalize_image_url('https://image.tmdb.org/' + 'a' * 3000)


@pytest.mark.parametrize(
    'url',
    ['https://www.kinopoisk.ru/film/1/', 'http://youtube.com/watch?v=1'],
)
def test_normalize_source_url_accepts_http(url: str) -> None:
    assert normalize_source_url(url) == url


@pytest.mark.parametrize('url', ['javascript:alert(1)', 'data:text/html,x', 'ftp://x/y'])
def test_normalize_source_url_rejects_bad_scheme(url: str) -> None:
    with pytest.raises(UnsafeUrlError):
        normalize_source_url(url)
