package yearrecap

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

const virtualCardIDBase = 2_100_000_000

// VirtualCardID is the synthetic user_card.id for a year recap library tile.
func VirtualCardID(year int) int {
	return virtualCardIDBase + year
}

// ParseVirtualCardYear returns recap year from a synthetic card id, or 0.
func ParseVirtualCardYear(cardID int) int {
	year := cardID - virtualCardIDBase
	if year < 2000 || year > 2100 {
		return 0
	}
	return year
}

// SeasonEnd is 15 Jan 23:59:59 UTC after recap year.
func SeasonEnd(recapYear int) time.Time {
	return time.Date(recapYear+1, time.January, 15, 23, 59, 59, 0, time.UTC)
}

// IsSeasonPinned reports whether recap tiles stay at the top of the recent grid.
func IsSeasonPinned(recapYear int, now time.Time) bool {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	return !now.After(SeasonEnd(recapYear))
}

// DisplayTitle is the profile library label for a recap year.
func DisplayTitle(year int) string {
	return fmt.Sprintf("Итоги %d", year)
}

// LibrarySnapshot is minimal row data for virtual library cards.
type LibrarySnapshot struct {
	UserID          uuid.UUID
	Year            int
	IsHidden        bool
	ListedAt        time.Time
	ComputedAt      time.Time
}

// VisibleInLibrary matches Python snapshot_visible_in_library.
func VisibleInLibrary(s LibrarySnapshot, viewerUserID uuid.UUID) bool {
	if s.ListedAt.IsZero() {
		return false
	}
	if s.IsHidden && viewerUserID != s.UserID {
		return false
	}
	return true
}

// ListedTimestamp prefers library_listed_at, else computed_at.
func ListedTimestamp(s LibrarySnapshot) time.Time {
	if !s.ListedAt.IsZero() {
		return s.ListedAt
	}
	return s.ComputedAt
}