from utils.log_redaction import redact_bot_token


def test_redacts_bot_token_in_url() -> None:
    url = 'https://api.telegram.org/bot123456789:AAHdqTcvCH1vGWJxfSeofSAs0K5PALDsaw/sendMessage'
    assert redact_bot_token(url) == 'https://api.telegram.org/bot<redacted>/sendMessage'


def test_leaves_plain_text_untouched() -> None:
    assert redact_bot_token('no token here') == 'no token here'
