"""Drop watch parties, watch sessions, and feed_post.watch_session_id.

Revision ID: q0r1s2t3u456
Revises: p9q0r1s2t345
"""

from collections.abc import Sequence

import sqlalchemy as sa
from alembic import op

revision: str = 'q0r1s2t3u456'
down_revision: str | Sequence[str] | None = 'p9q0r1s2t345'
branch_labels: str | Sequence[str] | None = None
depends_on: str | Sequence[str] | None = None


def upgrade() -> None:
    op.drop_index(op.f('ix_feed_post_watch_session_id'), table_name='feed_post')
    op.drop_constraint('fk_feed_post_watch_session_id', 'feed_post', type_='foreignkey')
    op.drop_column('feed_post', 'watch_session_id')

    op.drop_index(
        'ix_watch_party_watch_session_link_party_id',
        table_name='watch_party_watch_session_link',
    )
    op.drop_table('watch_party_watch_session_link')

    op.drop_index('ix_watch_party_member_user_status', table_name='watch_party_member')
    op.drop_index('ix_watch_party_member_party_status', table_name='watch_party_member')
    op.drop_index('ix_watch_party_member_status', table_name='watch_party_member')
    op.drop_index('ix_watch_party_member_user_id', table_name='watch_party_member')
    op.drop_index('ix_watch_party_member_party_id', table_name='watch_party_member')
    op.drop_table('watch_party_member')

    op.drop_index('ix_watch_session_status_first_rated_at', table_name='watch_session')
    op.drop_index('ix_watch_session_feed_post_id', table_name='watch_session')
    op.drop_index('ix_watch_session_source_watchlist_entry_id', table_name='watch_session')
    op.drop_index('ix_watch_session_status', table_name='watch_session')
    op.drop_index('ix_watch_session_anchor_catalog_item_id', table_name='watch_session')
    op.drop_index('ix_watch_session_anchor_film_id', table_name='watch_session')
    op.drop_index('ix_watch_session_initiator_user_id', table_name='watch_session')
    op.drop_table('watch_session')

    op.drop_index('ix_watch_party_status', table_name='watch_party')
    op.drop_index('ix_watch_party_film_id', table_name='watch_party')
    op.drop_index('ix_watch_party_host_user_id', table_name='watch_party')
    op.drop_index('ix_watch_party_invite_slug', table_name='watch_party')
    op.drop_table('watch_party')


def downgrade() -> None:
    raise NotImplementedError('watch parties and watch sessions removal is not reversible')
