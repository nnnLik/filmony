package support

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TruncateAll removes rows from all tables in the integration schema (faster than full bootstrap).
func TruncateAll(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	schema := testSchema()
	ctx := context.Background()
	rows, err := pool.Query(ctx, `
SELECT tablename FROM pg_tables WHERE schemaname = $1 AND tablename <> 'alembic_version'
`, schema)
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	defer rows.Close()
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan: %v", err)
		}
		tables = append(tables, fmt.Sprintf("%q.%q", schema, name))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("tables: %v", err)
	}
	if len(tables) == 0 {
		t.Fatal("integration schema has no tables (bootstrap missing or DB wedged); run: make backend-test-integration — if it hangs, INTEGRATION_RECREATE_TEST_DB=1 make backend-test-integration or docker restart homelab-postgres")
	}
	sql := "TRUNCATE " + joinComma(tables) + " RESTART IDENTITY CASCADE"
	if _, err := pool.Exec(ctx, sql); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}

func joinComma(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += ", "
		}
		out += p
	}
	return out
}
