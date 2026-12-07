from services.profile.export_my_user_cards_csv_telegram import _csv_safe


def test_neutralizes_formula_prefixes() -> None:
    for raw in ('=cmd', '+1', '-1', '@SUM', '\tfoo', '\rfoo'):
        assert _csv_safe(raw) == "'" + raw


def test_leaves_plain_text_untouched() -> None:
    assert _csv_safe('normal title') == 'normal title'


def test_passes_through_non_strings() -> None:
    assert _csv_safe(42) == 42
    assert _csv_safe(None) is None
