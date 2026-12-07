import pytest

from utils.provider_meta import PROVIDER_META_MAX_BYTES, validate_provider_meta


def test_accepts_small_flat_object() -> None:
    value = {'poster_url': 'https://image.tmdb.org/x.jpg', 'title': 'Film'}
    assert validate_provider_meta(value) == value


def test_accepts_none() -> None:
    assert validate_provider_meta(None) is None


def test_rejects_oversized() -> None:
    value = {'blob': 'x' * (PROVIDER_META_MAX_BYTES + 1)}
    with pytest.raises(ValueError, match='max'):
        validate_provider_meta(value)


def test_rejects_too_many_keys() -> None:
    value = {f'k{i}': 'v' for i in range(40)}
    with pytest.raises(ValueError, match='keys'):
        validate_provider_meta(value)


def test_rejects_deep_nesting() -> None:
    value = {'a': {'b': {'c': {'d': 'x'}}}}
    with pytest.raises(ValueError, match='nested'):
        validate_provider_meta(value)
