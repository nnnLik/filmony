"""Achievements v2: kinds, tiers, unlock context, notifications, feed sharing.

Revision ID: k2l3m4n5o678
Revises: k1l2m3n4o567, n3o4p5q6r789
"""

from collections.abc import Sequence

import sqlalchemy as sa
from alembic import op

revision: str = 'k2l3m4n5o678'
down_revision: str | Sequence[str] | None = ('k1l2m3n4o567', 'n3o4p5q6r789')
branch_labels: str | Sequence[str] | None = None
depends_on: str | Sequence[str] | None = None


def upgrade() -> None:
    op.add_column(
        'achievement',
        sa.Column(
            'kind',
            sa.String(length=16),
            server_default='collection',
            nullable=False,
        ),
    )
    op.add_column('achievement', sa.Column('family_slug', sa.String(length=64), nullable=True))
    op.add_column('achievement', sa.Column('tier', sa.SmallInteger(), nullable=True))
    op.add_column('achievement', sa.Column('target_value', sa.Integer(), nullable=True))
    op.add_column('achievement', sa.Column('progress_metric', sa.String(length=64), nullable=True))
    op.add_column(
        'achievement',
        sa.Column('sort_order', sa.Integer(), server_default='0', nullable=False),
    )
    op.alter_column(
        'achievement', 'collection_slug', existing_type=sa.String(length=64), nullable=True
    )
    op.drop_constraint('uq_achievement_collection_slug', 'achievement', type_='unique')
    op.create_index('ix_achievement_kind', 'achievement', ['kind'], unique=False)
    op.create_index('ix_achievement_family_slug', 'achievement', ['family_slug'], unique=False)
    op.create_index(
        'uq_achievement_collection_slug_partial',
        'achievement',
        ['collection_slug'],
        unique=True,
        postgresql_where=sa.text('collection_slug IS NOT NULL'),
    )

    op.add_column('user_achievement', sa.Column('unlock_context', sa.JSON(), nullable=True))
    op.add_column(
        'user_achievement',
        sa.Column('notified_at', sa.DateTime(timezone=True), nullable=True),
    )

    op.add_column('feed_post', sa.Column('achievement_id', sa.Integer(), nullable=True))
    op.create_index('ix_feed_post_achievement_id', 'feed_post', ['achievement_id'], unique=False)
    op.create_foreign_key(
        'fk_feed_post_achievement_id',
        'feed_post',
        'achievement',
        ['achievement_id'],
        ['id'],
        ondelete='SET NULL',
    )


def downgrade() -> None:
    op.drop_constraint('fk_feed_post_achievement_id', 'feed_post', type_='foreignkey')
    op.drop_index('ix_feed_post_achievement_id', table_name='feed_post')
    op.drop_column('feed_post', 'achievement_id')

    op.drop_column('user_achievement', 'notified_at')
    op.drop_column('user_achievement', 'unlock_context')

    op.drop_index('uq_achievement_collection_slug_partial', table_name='achievement')
    op.drop_index('ix_achievement_family_slug', table_name='achievement')
    op.drop_index('ix_achievement_kind', table_name='achievement')
    op.create_unique_constraint(
        'uq_achievement_collection_slug', 'achievement', ['collection_slug']
    )
    op.alter_column(
        'achievement', 'collection_slug', existing_type=sa.String(length=64), nullable=False
    )
    op.drop_column('achievement', 'sort_order')
    op.drop_column('achievement', 'progress_metric')
    op.drop_column('achievement', 'target_value')
    op.drop_column('achievement', 'tier')
    op.drop_column('achievement', 'family_slug')
    op.drop_column('achievement', 'kind')
