# Result — year-recap-go-profile-cli

Status: **complete** (integration test not run locally — Docker unavailable on agent VM).

## Root cause

After `backend-go` migration, `profile.ListUserCards` did not port Python `load_year_recap_library_items` / `merge_year_recaps_into_recent_page`. `year_recap_year` JSON fields existed but were never set; `year_recaps_only=true` returned an empty list. Profile UI (`MoviePosterGrid`) only shows recaps via virtual library cards, so everyone lost the entry despite DB snapshots.

Secondary: `PATCH /me/year-recap/{year}/visibility` wrote a non-existent `visibility` column instead of `is_hidden`.

## Implemented

- Go library merge + `year_recaps_only` filter (`internal/profile/year_recap_library.go`, `list_cards.go`).
- Virtual card helpers (`internal/yearrecap/library_card.go`).
- `filmony-cli year-recap precompute` (`internal/yearrecap/precompute.go`, `cmd/filmony-cli/cmd/year_recap.go`).
- Visibility PATCH fix (`handlers_writes.go`).
- Integration test `get_profile_year_recap_cards_test.go`.

## Verification

```bash
make backend-test-one target=apps/backend-go/tests/integration/get_profile_year_recap_cards_test.go
cd apps/backend-go && go test -count=1 ./internal/profile/...
```

CLI:

```bash
filmony-cli year-recap precompute --year 2026 --force
```
