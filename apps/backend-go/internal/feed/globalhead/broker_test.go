package globalhead_test

import (
	"context"
	"testing"
	"time"

	"github.com/filmony/filmony/backend-go/internal/feed/globalhead"
)

func TestBrokerInProcessBumpNotifiesSubscriber(t *testing.T) {
	b := globalhead.New(nil)
	b.ResetForTests()

	ch, init, unsub := b.Subscribe(context.Background())
	defer unsub()
	if init != 0 {
		t.Fatalf("init version: got %d, want 0", init)
	}

	v := b.Bump(context.Background())
	if v != 1 {
		t.Fatalf("bump: got %d, want 1", v)
	}

	select {
	case got := <-ch:
		if got != 1 {
			t.Fatalf("notify: got %d, want 1", got)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for version")
	}
}

func TestBrokerCurrentAfterBump(t *testing.T) {
	b := globalhead.New(nil)
	b.ResetForTests()
	_ = b.Bump(context.Background())
	if got := b.Current(context.Background()); got != 1 {
		t.Fatalf("current: got %d, want 1", got)
	}
}
