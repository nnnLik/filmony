from __future__ import annotations

import pytest

from conf.settings import AppEnv, settings
from tests.support import db_setup


class _DummyResult:
    def scalar_one(self) -> int:
        return 1


class _DummyConnection:
    def __init__(self) -> None:
        self.run_sync_called = False
        self.statements: list[str] = []

    async def run_sync(self, _: object) -> None:
        self.run_sync_called = True

    async def execute(self, statement: object, _parameters: object = None) -> _DummyResult:
        self.statements.append(str(statement))
        return _DummyResult()


class _DummyBeginContext:
    def __init__(self, conn: _DummyConnection) -> None:
        self._conn = conn

    async def __aenter__(self) -> _DummyConnection:
        return self._conn

    async def __aexit__(self, exc_type, exc, tb) -> None:  # type: ignore[override]
        return None


class _DummyEngine:
    def __init__(self, conn: _DummyConnection) -> None:
        self._conn = conn

    def connect(self) -> _DummyBeginContext:
        return _DummyBeginContext(self._conn)

    def begin(self) -> _DummyBeginContext:
        return _DummyBeginContext(self._conn)


@pytest.mark.asyncio
async def test_drop_all_tables_rejects_non_test_env(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setattr(settings.app, 'ENV', AppEnv.DEV)

    with pytest.raises(RuntimeError, match='outside test environment'):
        await db_setup.drop_all_tables()


@pytest.mark.asyncio
async def test_create_all_tables_rejects_non_test_env(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setattr(settings.app, 'ENV', AppEnv.DEV)

    with pytest.raises(RuntimeError, match='outside test environment'):
        await db_setup.create_all_tables()


@pytest.mark.asyncio
async def test_drop_all_tables_runs_metadata_drop_all(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setattr(settings.app, 'ENV', AppEnv.TEST)

    conn = _DummyConnection()
    engine = _DummyEngine(conn)
    monkeypatch.setattr(db_setup, 'get_engine', lambda: engine)

    await db_setup.drop_all_tables()

    assert conn.run_sync_called


@pytest.mark.asyncio
async def test_reset_worker_schema_recreates_schema(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setattr(settings.app, 'ENV', AppEnv.TEST)
    monkeypatch.setenv('PYTEST_DB_SCHEMA', 'pytest_gw2')

    conn = _DummyConnection()
    engine = _DummyEngine(conn)
    monkeypatch.setattr(db_setup, 'get_engine', lambda: engine)

    await db_setup.reset_worker_schema()

    joined = '\n'.join(conn.statements)
    assert 'pg_tables' in joined and 'schemaname' in joined
    assert 'lock_timeout' in joined
    assert 'pg_terminate_backend' in joined
    assert 'DROP SCHEMA IF EXISTS "pytest_gw2" CASCADE' in joined
    assert 'CREATE SCHEMA "pytest_gw2"' in joined
