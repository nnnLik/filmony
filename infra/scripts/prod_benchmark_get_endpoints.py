#!/usr/bin/env python3
"""Benchmark all FastAPI GET routes on production (run inside filmony-backend container)."""
from __future__ import annotations

import argparse
import asyncio
import json
import re
import statistics
import time
from dataclasses import asdict, dataclass
from typing import Any
from uuid import UUID

import httpx
from sqlalchemy import select, text

from conf import settings
from core.database import get_session_factory
from lib.genre_slug import genre_slug
from main import app
from models.catalog_item import CatalogItem
from models.feed_post import FeedPost
from models.film import Film
from models.taste_quiz_invite import TasteQuizInvite
from models.taste_quiz_session import TasteQuizSession
from models.user import User
from models.user_card import UserCard
from services.auth.issue_session_jwt import IssueSessionJwtService

_PARAM_RE = re.compile(r'\{([^}:]+)(?::[^}]+)?\}')

# Short profile: fewer iterations on heavy / large payloads.
_HEAVY_PATH_SUBSTRINGS = (
    '/media/',
    '.mp3',
    '/bootstrap',
    'community-cards',
    '/comments',
    '/search',
)
_SUPER_HEAVY_EXACT = (
    '/api/cards/feed',
    '/api/me/bootstrap',
)

# ASGI in-process: эти маршруты на проде зависают >45s (отдельно мерить через HTTP).
_SKIP_TEMPLATES: frozenset[str] = frozenset({
    '/api/feed/global',
    '/api/feed/global/events',
})


def _iterations_for_path(template: str, *, profile: str, default: int) -> int:
    if profile == 'short':
        if template in _SUPER_HEAVY_EXACT:
            return 3
        if any(s in template for s in _HEAVY_PATH_SUBSTRINGS):
            return 5
        if '/feed' in template or 'year-recap' in template:
            return 5
        return 15
    return default


_REQUEST_TIMEOUT_S = 45.0


def _atomic_write_json(path: str, payload: dict[str, Any]) -> None:
    import os

    dirname = os.path.dirname(path)
    if dirname:
        os.makedirs(dirname, exist_ok=True)
    tmp = f'{path}.tmp'
    try:
        with open(tmp, 'w', encoding='utf-8') as f:
            json.dump(payload, f, ensure_ascii=False, indent=2)
        os.replace(tmp, path)
    except OSError:
        with open(path, 'w', encoding='utf-8') as f:
            json.dump(payload, f, ensure_ascii=False, indent=2)
        try:
            os.remove(tmp)
        except OSError:
            pass


@dataclass
class EndpointResult:
    method: str
    path_template: str
    path_resolved: str
    auth: bool
    iterations: int
    status_mode: int
    status_counts: dict[str, int]
    latency_ms_avg: float | None
    latency_ms_p50: float | None
    latency_ms_p95: float | None
    body_bytes_avg: float | None
    errors: int
    skipped: bool
    skip_reason: str | None
    container_mem_mib_avg: float | None


def _read_container_mem_mib() -> float | None:
    for p in (
        '/sys/fs/cgroup/memory.current',
        '/sys/fs/cgroup/memory/memory.usage_in_bytes',
    ):
        try:
            with open(p, encoding='utf-8') as f:
                return int(f.read().strip().split()[0]) / (1024 * 1024)
        except OSError:
            continue
    return None


def _collect_get_paths() -> list[str]:
    paths: set[str] = set()
    for r in app.routes:
        methods = getattr(r, 'methods', None)
        if methods and 'GET' in methods:
            paths.add(r.path)
    return sorted(paths)


def _path_needs_auth(path: str) -> bool:
    return path not in ('/', '/health', '/health/ready')


async def _load_param_context(user_id: UUID) -> dict[str, Any]:
    ctx: dict[str, Any] = {
        'user_id': str(user_id),
        'year': 2025,
        'month': 12,
        'period_key': '2025-W50',
    }
    sf = get_session_factory()
    async with sf() as session:
        card = (
            await session.execute(
                select(UserCard.id, UserCard.film_id, UserCard.catalog_item_id)
                .where(
                    UserCard.user_id == user_id,
                    UserCard.is_planned.is_(False),
                    UserCard.rating >= 1,
                )
                .limit(1),
            )
        ).first()
        if card:
            ctx['card_id'] = int(card.id)
            if card.film_id:
                ctx['film_id'] = int(card.film_id)
            if card.catalog_item_id:
                ctx['catalog_item_id'] = int(card.catalog_item_id)

        film_row = (
            await session.execute(
                select(
                    Film.id,
                    Film.kinopoisk_id,
                    Film.primary_director_kinopoisk_id,
                    Film.franchise_key,
                )
                .join(UserCard, UserCard.film_id == Film.id)
                .where(UserCard.user_id == user_id, UserCard.rating >= 1)
                .limit(1),
            )
        ).first()
        if film_row:
            ctx.setdefault('film_id', int(film_row.id))
            ctx['kinopoisk_id'] = int(film_row.kinopoisk_id)
            if film_row.primary_director_kinopoisk_id:
                ctx['director_kinopoisk_id'] = int(film_row.primary_director_kinopoisk_id)
            if film_row.franchise_key:
                ctx['franchise_key'] = str(film_row.franchise_key)

        genres_raw = (
            await session.execute(
                select(Film.genres)
                .join(UserCard, UserCard.film_id == Film.id)
                .where(UserCard.user_id == user_id)
                .limit(1),
            )
        ).scalar_one_or_none()
        if genres_raw and isinstance(genres_raw, list) and genres_raw:
            ctx['genre_slug'] = genre_slug(str(genres_raw[0]))

        post_id = (
            await session.execute(
                select(FeedPost.id)
                .where(FeedPost.user_id == user_id)
                .order_by(FeedPost.id.desc())
                .limit(1),
            )
        ).scalar_one_or_none()
        if post_id is not None:
            ctx['post_id'] = int(post_id)

        slug = (
            await session.execute(
                text(
                    'SELECT slug FROM collection WHERE is_active IS TRUE ORDER BY id LIMIT 1',
                ),
            )
        ).scalar_one_or_none()
        if slug:
            ctx['slug'] = str(slug)

        actor_kp = (
            await session.execute(
                text(
                    """
                    SELECT p.kinopoisk_id
                    FROM person p
                    JOIN film_actor fa ON fa.person_id = p.id
                    JOIN user_card uc ON uc.film_id = fa.film_id
                    WHERE uc.user_id = :uid
                    LIMIT 1
                    """
                ),
                {'uid': user_id},
            )
        ).scalar_one_or_none()
        if actor_kp:
            ctx['actor_kinopoisk_id'] = int(actor_kp)

        digest_pk = (
            await session.execute(
                text(
                    """
                    SELECT period_key FROM personal_digest_delivery_state
                    WHERE user_id = :uid AND period = 'week'
                    ORDER BY period_key DESC LIMIT 1
                    """
                ),
                {'uid': user_id},
            )
        ).scalar_one_or_none()
        if digest_pk:
            ctx['period_key'] = str(digest_pk)

        session_id = (
            await session.execute(
                select(TasteQuizSession.id)
                .where(
                    (TasteQuizSession.owner_user_id == user_id)
                    | (TasteQuizSession.guesser_user_id == user_id),
                )
                .order_by(TasteQuizSession.created_at.desc())
                .limit(1),
            )
        ).scalar_one_or_none()
        if session_id:
            ctx['session_id'] = str(session_id)

        invite_tok = (
            await session.execute(
                select(TasteQuizInvite.token)
                .where(TasteQuizInvite.owner_user_id == user_id)
                .order_by(TasteQuizInvite.created_at.desc())
                .limit(1),
            )
        ).scalar_one_or_none()
        if invite_tok:
            ctx['token'] = str(invite_tok)

        comment_id = (
            await session.execute(
                text(
                    """
                    SELECT c.id FROM card_comment c
                    JOIN user_card uc ON uc.id = c.card_id
                    WHERE uc.user_id = :uid
                    ORDER BY c.id DESC LIMIT 1
                    """
                ),
                {'uid': user_id},
            )
        ).scalar_one_or_none()
        if comment_id:
            ctx['comment_id'] = int(comment_id)

        fp_comment = (
            await session.execute(
                text(
                    """
                    SELECT id FROM feed_post_comment
                    WHERE feed_post_id = :pid
                    ORDER BY id DESC LIMIT 1
                    """
                ),
                {'pid': ctx.get('post_id')},
            )
        ).scalar_one_or_none()
        if fp_comment:
            ctx['feed_post_comment_id'] = int(fp_comment)

        try:
            asset = (
                await session.execute(
                    text('SELECT asset_key FROM reaction_type LIMIT 1'),
                ),
            ).scalar_one_or_none()
            if asset:
                ctx['asset_key'] = str(asset)
        except Exception:
            ctx.setdefault('asset_key', 'reactions/benchmark-probe')

        catalog_id = (
            await session.execute(
                select(CatalogItem.id)
                .join(UserCard, UserCard.catalog_item_id == CatalogItem.id)
                .where(UserCard.user_id == user_id)
                .limit(1),
            )
        ).scalar_one_or_none()
        if catalog_id:
            ctx.setdefault('catalog_item_id', int(catalog_id))

        # Proxy media keys: use a minimal safe placeholder; many return 404 without real object.
        ctx.setdefault('media_key', 'benchmark-probe/unlikely')

    return ctx


def _resolve_path(template: str, ctx: dict[str, Any]) -> tuple[str | None, str | None]:
    def repl(match: re.Match[str]) -> str:
        name = match.group(1)
        if name == 'kinopoisk_id':
            if '/directors/' in template and ctx.get('director_kinopoisk_id'):
                return str(ctx['director_kinopoisk_id'])
            if '/actors/' in template and ctx.get('actor_kinopoisk_id'):
                return str(ctx['actor_kinopoisk_id'])
            if ctx.get('kinopoisk_id'):
                return str(ctx['kinopoisk_id'])
        mapping = {
            'user_id': 'user_id',
            'film_id': 'film_id',
            'card_id': 'card_id',
            'catalog_item_id': 'catalog_item_id',
            'post_id': 'post_id',
            'comment_id': 'comment_id',
            'franchise_key': 'franchise_key',
            'period_key': 'period_key',
            'session_id': 'session_id',
            'token': 'token',
            'year': 'year',
            'month': 'month',
            'media_key': 'media_key',
            'asset_key': 'asset_key',
        }
        if name == 'slug':
            if '/genres/' in template and ctx.get('genre_slug'):
                return str(ctx['genre_slug'])
            if ctx.get('slug'):
                return str(ctx['slug'])
        if name in mapping and ctx.get(mapping[name]) is not None:
            val = ctx[mapping[name]]
            return str(val)
        raise KeyError(name)

    try:
        resolved = _PARAM_RE.sub(repl, template)
    except KeyError as exc:
        return None, f'missing path param: {exc.args[0]}'
    if '{' in resolved:
        return None, 'unresolved path template'
    return resolved, None


def _flush_payload(
    *,
    out_path: str,
    profile_slug: str,
    user: User,
    benchmark_profile: str,
    iterations_default: int,
    paths: list[str],
    results: list[EndpointResult],
    status: str,
) -> None:
    mem_all = [r.container_mem_mib_avg for r in results if r.container_mem_mib_avg is not None]
    tested = sum(1 for r in results if not r.skipped)
    payload = {
        'meta': {
            'status': status,
            'benchmark_profile': benchmark_profile,
            'profile_slug': profile_slug,
            'user_id': str(user.id),
            'username': user.username,
            'iterations_default': iterations_default,
            'transport': 'asgi_in_process',
            'timestamp_utc': time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime()),
            'endpoint_count': len(paths),
            'endpoints_recorded': len(results),
            'endpoints_tested': tested,
            'container_mem_mib_overall_avg': statistics.mean(mem_all) if mem_all else None,
        },
        'results': [asdict(r) for r in results],
    }
    _atomic_write_json(out_path, payload)


async def run_benchmark(
    *,
    profile_slug: str,
    iterations: int,
    benchmark_profile: str,
    out_path: str,
) -> dict[str, Any]:
    sf = get_session_factory()
    async with sf() as session:
        user = (
            await session.execute(select(User).where(User.profile_slug == profile_slug))
        ).scalar_one_or_none()
        if user is None:
            raise SystemExit(f'user not found: {profile_slug!r}')

    token = IssueSessionJwtService().execute(user.id)
    ctx = await _load_param_context(user.id)
    paths = _collect_get_paths()
    results: list[EndpointResult] = []
    done_templates: set[str] = set()

    import os

    if os.path.isfile(out_path):
        try:
            with open(out_path, encoding='utf-8') as f:
                prior = json.load(f)
            if prior.get('meta', {}).get('status') == 'complete':
                return prior
            for row in prior.get('results', []):
                results.append(EndpointResult(**row))
                done_templates.add(row['path_template'])
            print(f'resume: {len(done_templates)} endpoints already recorded', flush=True)
        except (json.JSONDecodeError, OSError, TypeError):
            pass

    _flush_payload(
        out_path=out_path,
        profile_slug=profile_slug,
        user=user,
        benchmark_profile=benchmark_profile,
        iterations_default=iterations,
        paths=paths,
        results=results,
        status='in_progress',
    )

    transport = httpx.ASGITransport(app=app)
    async with httpx.AsyncClient(
        transport=transport,
        base_url='http://test',
        timeout=httpx.Timeout(_REQUEST_TIMEOUT_S),
    ) as client:
        for idx, template in enumerate(paths, start=1):
            if template in done_templates:
                continue
            print(f'[{idx}/{len(paths)}] {template}', flush=True)
            if template in _SKIP_TEMPLATES:
                results.append(
                    EndpointResult(
                        method='GET',
                        path_template=template,
                        path_resolved='',
                        auth=_path_needs_auth(template),
                        iterations=0,
                        status_mode=0,
                        status_counts={},
                        latency_ms_avg=None,
                        latency_ms_p50=None,
                        latency_ms_p95=None,
                        body_bytes_avg=None,
                        errors=0,
                        skipped=True,
                        skip_reason='excluded_asgi_hang_use_http',
                        container_mem_mib_avg=_read_container_mem_mib(),
                    ),
                )
                _flush_payload(
                    out_path=out_path,
                    profile_slug=profile_slug,
                    user=user,
                    benchmark_profile=benchmark_profile,
                    iterations_default=iterations,
                    paths=paths,
                    results=results,
                    status='in_progress',
                )
                continue
            resolved, skip_reason = _resolve_path(template, ctx)
            if resolved is None:
                results.append(
                    EndpointResult(
                        method='GET',
                        path_template=template,
                        path_resolved='',
                        auth=_path_needs_auth(template),
                        iterations=0,
                        status_mode=0,
                        status_counts={},
                        latency_ms_avg=None,
                        latency_ms_p50=None,
                        latency_ms_p95=None,
                        body_bytes_avg=None,
                        errors=0,
                        skipped=True,
                        skip_reason=skip_reason,
                        container_mem_mib_avg=None,
                    ),
                )
                _flush_payload(
                    out_path=out_path,
                    profile_slug=profile_slug,
                    user=user,
                    benchmark_profile=benchmark_profile,
                    iterations_default=iterations,
                    paths=paths,
                    results=results,
                    status='in_progress',
                )
                continue

            n_iter = _iterations_for_path(
                template,
                profile=benchmark_profile,
                default=iterations,
            )
            headers = {}
            if _path_needs_auth(template):
                headers['Authorization'] = f'Bearer {token}'

            latencies: list[float] = []
            sizes: list[int] = []
            statuses: list[int] = []
            errors = 0
            mem_samples: list[float] = []

            for _ in range(n_iter):
                m0 = _read_container_mem_mib()
                if m0 is not None:
                    mem_samples.append(m0)
                t0 = time.perf_counter()
                try:
                    resp = await asyncio.wait_for(
                        client.get(resolved, headers=headers),
                        timeout=_REQUEST_TIMEOUT_S,
                    )
                    latencies.append((time.perf_counter() - t0) * 1000)
                    statuses.append(resp.status_code)
                    sizes.append(len(resp.content))
                except (asyncio.TimeoutError, Exception):
                    errors += 1
                m1 = _read_container_mem_mib()
                if m1 is not None:
                    mem_samples.append(m1)

            status_counts: dict[str, int] = {}
            for st in statuses:
                status_counts[str(st)] = status_counts.get(str(st), 0) + 1
            mode = statistics.mode(statuses) if statuses else 0
            p95 = None
            if len(latencies) >= 5:
                ordered = sorted(latencies)
                p95 = ordered[int(0.95 * (len(ordered) - 1))]

            results.append(
                EndpointResult(
                    method='GET',
                    path_template=template,
                    path_resolved=resolved,
                    auth=_path_needs_auth(template),
                    iterations=n_iter,
                    status_mode=mode,
                    status_counts=status_counts,
                    latency_ms_avg=statistics.mean(latencies) if latencies else None,
                    latency_ms_p50=statistics.median(latencies) if latencies else None,
                    latency_ms_p95=p95,
                    body_bytes_avg=statistics.mean(sizes) if sizes else None,
                    errors=errors,
                    skipped=False,
                    skip_reason=None,
                    container_mem_mib_avg=(
                        statistics.mean(mem_samples) if mem_samples else None
                    ),
                ),
            )
            _flush_payload(
                out_path=out_path,
                profile_slug=profile_slug,
                user=user,
                benchmark_profile=benchmark_profile,
                iterations_default=iterations,
                paths=paths,
                results=results,
                status='in_progress',
            )

    _flush_payload(
        out_path=out_path,
        profile_slug=profile_slug,
        user=user,
        benchmark_profile=benchmark_profile,
        iterations_default=iterations,
        paths=paths,
        results=results,
        status='complete',
    )
    with open(out_path, encoding='utf-8') as f:
        return json.load(f)


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument('--user-profile-slug', default='u83128ffb7116')
    parser.add_argument(
        '--benchmark-profile',
        choices=('full', 'short'),
        default='short',
        help='short: 15 iter (5 on heavy paths); full: --iterations for all',
    )
    parser.add_argument('--iterations', type=int, default=50)
    parser.add_argument('--out', default='/tmp/get-benchmark.json')
    args = parser.parse_args()
    payload = asyncio.run(
        run_benchmark(
            profile_slug=args.user_profile_slug,
            iterations=args.iterations,
            benchmark_profile=args.benchmark_profile,
            out_path=args.out,
        ),
    )
    tested = sum(1 for r in payload['results'] if not r['skipped'])
    print(f'done {args.out} endpoints={len(payload["results"])} tested={tested}')


if __name__ == '__main__':
    main()