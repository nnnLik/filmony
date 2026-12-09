from __future__ import annotations

from types import SimpleNamespace

from const.developers import DEVELOPER_TELEGRAM_USER_IDS, is_developer_telegram_id
from services.developer.is_developer import IsDeveloperService


def test_allowlist_contains_expected_developer() -> None:
    assert 475835202 in DEVELOPER_TELEGRAM_USER_IDS


def test_is_developer_telegram_id_true_for_allowlisted() -> None:
    assert is_developer_telegram_id(475835202) is True


def test_is_developer_telegram_id_false_for_others() -> None:
    assert is_developer_telegram_id(1) is False
    assert is_developer_telegram_id(475835201) is False
    assert is_developer_telegram_id(475835203) is False


def test_is_developer_service_uses_telegram_user_id_only() -> None:
    service = IsDeveloperService.build()

    developer = SimpleNamespace(telegram_user_id=475835202)
    regular = SimpleNamespace(telegram_user_id=42)

    assert service.execute(developer) is True
    assert service.execute(regular) is False
