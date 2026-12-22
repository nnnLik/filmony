package pgconv

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

// NumericPtr returns a float64 pointer from pgtype.Numeric.
func NumericPtr(n pgtype.Numeric) *float64 {
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return nil
	}
	v := f.Float64
	return &v
}

// NumericFromFloatPtr encodes an optional float as pgtype.Numeric for writes.
func NumericFromFloatPtr(f *float64) pgtype.Numeric {
	var n pgtype.Numeric
	if f == nil {
		return n
	}
	_ = n.Scan(*f)
	return n
}

// TimestamptzFromPtr converts optional time to pgtype.Timestamptz.
func TimestamptzFromPtr(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

// TimestamptzPtr returns a time pointer from pgtype.Timestamptz.
func TimestamptzPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

// UUID converts a google/uuid to pgtype.UUID.
func UUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

// UUIDs converts a slice of google/uuid to pgtype.UUID.
func UUIDs(ids []uuid.UUID) []pgtype.UUID {
	out := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		out[i] = UUID(id)
	}
	return out
}

// FromUUID converts pgtype.UUID to google/uuid.
func FromUUID(id pgtype.UUID) uuid.UUID {
	if !id.Valid {
		return uuid.Nil
	}
	return uuid.UUID(id.Bytes)
}

// TextPtr returns a string pointer from pgtype.Text.
func TextPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

// Int2Ptr returns an int pointer from pgtype.Int2.
func Int2Ptr(i pgtype.Int2) *int {
	if !i.Valid {
		return nil
	}
	v := int(i.Int16)
	return &v
}

// Int4Ptr returns an int pointer from pgtype.Int4.
func Int4Ptr(i pgtype.Int4) *int {
	if !i.Valid {
		return nil
	}
	v := int(i.Int32)
	return &v
}

// Int32s converts ints to int32 slice for sqlc array parameters.
func Int32s(ids []int) ([]int32, error) {
	return safeint.Int32s(ids)
}
