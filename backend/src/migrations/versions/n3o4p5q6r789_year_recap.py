"""Add year_recap_snapshot and year_recap_delivery_state.

Revision ID: n3o4p5q6r789
Revises: m2n3o4p5q678
"""

from collections.abc import Sequence

import sqlalchemy as sa
from alembic import op
from sqlalchemy.dialects import postgresql

revision: str = 'n3o4p5q6r789'
down_revision: str | Sequence[str] | None = 'm2n3o4p5q678'
branch_labels: str | Sequence[str] | None = None
depends_on: str | Sequence[str] | None = None


def upgrade() -> None:
    op.create_table(
        'year_recap_snapshot',
        sa.Column('id', sa.Integer(), autoincrement=True, nullable=False),
        sa.Column(
            'created_at',
            sa.DateTime(timezone=True),
            server_default=sa.text('now()'),
            nullable=False,
        ),
        sa.Column('user_id', sa.Uuid(), nullable=False),
        sa.Column('year', sa.Integer(), nullable=False),
        sa.Column('payload', postgresql.JSONB(astext_type=sa.Text()), nullable=False),
        sa.Column('payload_version', sa.Integer(), server_default='1', nullable=False),
        sa.Column(
            'computed_at',
            sa.DateTime(timezone=True),
            server_default=sa.text('now()'),
            nullable=False,
        ),
        sa.Column('is_final', sa.Boolean(), server_default=sa.text('false'), nullable=False),
        sa.Column('is_hidden', sa.Boolean(), server_default=sa.text('false'), nullable=False),
        sa.ForeignKeyConstraint(['user_id'], ['user.id'], ondelete='CASCADE'),
        sa.PrimaryKeyConstraint('id'),
        sa.UniqueConstraint('user_id', 'year', name='uq_year_recap_snapshot_user_year'),
        comment='Persisted year recap payload per user and year',
    )
    op.create_index(
        'ix_year_recap_snapshot_user_id',
        'year_recap_snapshot',
        ['user_id'],
        unique=False,
    )

    op.create_table(
        'year_recap_delivery_state',
        sa.Column('id', sa.Integer(), autoincrement=True, nullable=False),
        sa.Column(
            'created_at',
            sa.DateTime(timezone=True),
            server_default=sa.text('now()'),
            nullable=False,
        ),
        sa.Column('user_id', sa.Uuid(), nullable=False),
        sa.Column('year', sa.Integer(), nullable=False),
        sa.Column('phase', sa.String(length=16), nullable=False),
        sa.Column(
            'sent_at',
            sa.DateTime(timezone=True),
            server_default=sa.text('now()'),
            nullable=False,
        ),
        sa.ForeignKeyConstraint(['user_id'], ['user.id'], ondelete='CASCADE'),
        sa.PrimaryKeyConstraint('id'),
        sa.UniqueConstraint(
            'user_id',
            'year',
            'phase',
            name='uq_year_recap_delivery_user_year_phase',
        ),
        comment='Idempotent year recap Telegram sends (preliminary|final)',
    )
    op.create_index(
        'ix_year_recap_delivery_state_user_id',
        'year_recap_delivery_state',
        ['user_id'],
        unique=False,
    )


def downgrade() -> None:
    op.drop_index(
        'ix_year_recap_delivery_state_user_id',
        table_name='year_recap_delivery_state',
    )
    op.drop_table('year_recap_delivery_state')
    op.drop_index('ix_year_recap_snapshot_user_id', table_name='year_recap_snapshot')
    op.drop_table('year_recap_snapshot')
