"""Year recap snapshots: library_listed_at for profile library cards.

Revision ID: o8p9q0r1s234
Revises: k2l3m4n5o678
"""

from collections.abc import Sequence

import sqlalchemy as sa
from alembic import op

revision: str = 'o8p9q0r1s234'
down_revision: str | Sequence[str] | None = 'k2l3m4n5o678'
branch_labels: str | Sequence[str] | None = None
depends_on: str | Sequence[str] | None = None


def upgrade() -> None:
    op.add_column(
        'year_recap_snapshot',
        sa.Column('library_listed_at', sa.DateTime(timezone=True), nullable=True),
    )
    op.execute(
        sa.text(
            'UPDATE year_recap_snapshot SET library_listed_at = computed_at '
            'WHERE library_listed_at IS NULL',
        ),
    )


def downgrade() -> None:
    op.drop_column('year_recap_snapshot', 'library_listed_at')
