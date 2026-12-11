#!/usr/bin/env python3
"""Reset pytest worker schema and create tables (integration test bootstrap)."""

from __future__ import annotations

import asyncio
import os

os.environ.setdefault('ENV', 'test')


async def _main() -> None:
    from tests.support import db_setup

    schema = db_setup._worker_schema()
    print(f'bootstrap schema {schema!r}…', flush=True)
    await db_setup.reset_worker_schema()
    print('schema reset', flush=True)
    await db_setup.create_all_tables()
    print('tables created', flush=True)


if __name__ == '__main__':
    asyncio.run(_main())
