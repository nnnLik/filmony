package cards

import (
	"testing"

	"github.com/google/uuid"
)

func TestPickViewerCard_prefersRatedOverPlanned(t *testing.T) {
	uid := uuid.New()
	rows := []viewerParts{
		{userID: uid, cardID: 1, isPlanned: true},
		{userID: uid, cardID: 2, rating: 8, isPlanned: false},
	}
	got := pickViewerCard(rows)
	if got == nil || got.cardID != 2 {
		t.Fatalf("got %+v", got)
	}
}
