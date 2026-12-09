"""Add user_developer_mode for the developer-mode toggle.

Revision ID: m2n3o4p5q678
Revises: k1l2m3n4o567
"""

from collections.abc import Sequence

import sqlalchemy as sa
from alembic import op

revision: str = 'm2n3o4p5q678'
down_revision: str | Sequence[str] | None = 'k1l2m3n4o567'
branch_labels: str | Sequence[str] | None = None
depends_on: str | Sequence[str] | None = None


def upgrade() -> None:
    op.create_table(
        'user_developer_mode',
        sa.Column('id', sa.Integer(), autoincrement=True, nullable=False),
        sa.Column(
            'created_at',
            sa.DateTime(timezone=True),
            server_default=sa.text('now()'),
            nullable=False,
        ),
        sa.Column('user_id', sa.Uuid(), nullable=False),
        sa.Column('enabled', sa.Boolean(), server_default=sa.text('false'), nullable=False),
        sa.Column(
            'updated_at',
            sa.DateTime(timezone=True),
            server_default=sa.text('now()'),
            nullable=False,
        ),
        sa.ForeignKeyConstraint(['user_id'], ['user.id'], ondelete='CASCADE'),
        sa.PrimaryKeyConstraint('id'),
        sa.UniqueConstraint('user_id', name='uq_user_developer_mode_user_id'),
        comment='Server-side developer mode toggle for allowlisted Telegram users',
    )
    op.create_index(
        'ix_user_developer_mode_user_id',
        'user_developer_mode',
        ['user_id'],
        unique=False,
    )


def downgrade() -> None:
    op.drop_index('ix_user_developer_mode_user_id', table_name='user_developer_mode')
    op.drop_table('user_developer_mode')
