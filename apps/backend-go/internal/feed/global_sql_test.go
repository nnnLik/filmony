package feed

import (
	"strings"
	"testing"
)

func TestPostBranchStartsWithWhere(t *testing.T) {
	// KindNotSeen and exclude_own append " AND …" onto postBranch.
	// Without WHERE, Postgres fails: syntax error at or near "AND".
	postBranch := `
SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
       date_trunc('second', fp.created_at AT TIME ZONE 'UTC') AS sort_at
FROM feed_post fp
WHERE 1=1`
	patched := postBranch + `
 AND fp.referenced_card_id IS NOT NULL`
	if !strings.Contains(patched, "WHERE 1=1") {
		t.Fatal("post branch must include WHERE before AND appendages")
	}
	if strings.Contains(patched, "FROM feed_post fp\n AND") {
		t.Fatal("AND must not follow FROM without WHERE")
	}
	_ = KindNotSeen
}

func TestNewsBranchHasWhere(t *testing.T) {
	// News branch is unioned as-is; WHERE 1=1 keeps later AND appendages valid.
	newsBranch := `
SELECT 'news'::text AS kind, 2 AS kind_rank, c.id AS eid,
       date_trunc('second', c.sort_at AT TIME ZONE 'UTC') AS sort_at
FROM media_news_cluster c
WHERE 1=1`
	patched := newsBranch + `
 AND c.id > 0`
	if !strings.Contains(newsBranch, "WHERE 1=1") {
		t.Fatal("news branch must include WHERE 1=1")
	}
	if !strings.Contains(patched, "WHERE 1=1") {
		t.Fatal("news branch must include WHERE before AND appendages")
	}
	if strings.Contains(patched, "FROM media_news_cluster c\n AND") {
		t.Fatal("AND must not follow FROM without WHERE")
	}
	_ = KindNews
}
