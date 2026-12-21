package dbmigrate_test

import (
	"testing"

	"github.com/filmony/filmony/backend-go/internal/dbmigrate"
)

func TestGooseUpSQLNoMarkers(t *testing.T) {
	in := "UPDATE user_card SET is_planned = FALSE;\n"
	if got := dbmigrate.GooseUpSQL(in); got != in[:len(in)-1] {
		t.Fatalf("got %q", got)
	}
}

func TestGooseUpSQLOnlyUpSection(t *testing.T) {
	in := `-- +goose Up
ALTER TABLE t ADD COLUMN c int;

-- +goose Down
ALTER TABLE t DROP COLUMN c;
`
	got := dbmigrate.GooseUpSQL(in)
	want := "ALTER TABLE t ADD COLUMN c int;"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
