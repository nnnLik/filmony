"""Gate access requests for friends-only onboarding.

Revision ID: p9q0r1s2t345
Revises: o8p9q0r1s234
"""

from collections.abc import Sequence

import sqlalchemy as sa
from alembic import op

revision: str = 'p9q0r1s2t345'
down_revision: str | Sequence[str] | None = 'o8p9q0r1s234'
branch_labels: str | Sequence[str] | None = None
depends_on: str | Sequence[str] | None = None


def upgrade() -> None:
    op.create_table(
        'gate_access_request',
        sa.Column('id', sa.Uuid(), nullable=False),
        sa.Column('telegram_user_id', sa.BigInteger(), nullable=False),
        sa.Column('username', sa.String(length=255), nullable=True),
        sa.Column('first_name', sa.String(length=255), nullable=True),
        sa.Column('last_name', sa.String(length=255), nullable=True),
        sa.Column('photo_url', sa.String(length=2048), nullable=True),
        sa.Column('language_code', sa.String(length=32), nullable=True),
        sa.Column('cool_requested_at', sa.DateTime(timezone=True), nullable=True),
        sa.Column(
            'created_at',
            sa.DateTime(timezone=True),
            server_default=sa.text('now()'),
            nullable=False,
        ),
        sa.Column(
            'updated_at',
            sa.DateTime(timezone=True),
            server_default=sa.text('now()'),
            nullable=False,
        ),
        sa.PrimaryKeyConstraint('id'),
        sa.UniqueConstraint('telegram_user_id', name='uq_gate_access_request_telegram_user_id'),
    )
    op.create_index(
        'ix_gate_access_request_telegram_user_id',
        'gate_access_request',
        ['telegram_user_id'],
        unique=False,
    )


def downgrade() -> None:
    op.drop_index('ix_gate_access_request_telegram_user_id', table_name='gate_access_request')
    op.drop_table('gate_access_request')
