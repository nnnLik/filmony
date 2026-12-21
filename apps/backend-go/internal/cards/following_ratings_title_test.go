package cards

import "testing"

func TestTitleMatchSQL_bothAnchors(t *testing.T) {
	fid, cid := 10, 20
	sql, args := titleMatchSQL(&fid, &cid, 2)
	if sql != "(uc.film_id = $2 OR uc.catalog_item_id = $3)" {
		t.Fatalf("sql %q", sql)
	}
	if len(args) != 2 || args[0] != 10 || args[1] != 20 {
		t.Fatalf("args %+v", args)
	}
}
