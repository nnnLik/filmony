package profile

import (
	"testing"
	"time"
)

func TestDecodeRecentCursor_rec1_example(t *testing.T) {
	t.Parallel()
	cur := "rec1.1790623201276558.1064"
	ts, cid, nullable, ok := decodeRecentCursor(cur)
	if !ok || nullable {
		t.Fatalf("decode failed: ok=%v nullable=%v", ok, nullable)
	}
	if cid != 1064 {
		t.Fatalf("cid=%d", cid)
	}
	want := time.UnixMicro(1790623201276558).UTC()
	if !ts.Equal(want) {
		t.Fatalf("ts=%v want %v", ts, want)
	}
}
