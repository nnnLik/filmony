package sse_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/sse"
)

func TestAcquireLimitTwoStreams(t *testing.T) {
	sse.ResetLimitsForTests()
	id := uuid.New()

	rel1, err := sse.Acquire(id)
	if err != nil {
		t.Fatal(err)
	}
	rel2, err := sse.Acquire(id)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sse.Acquire(id)
	if err != sse.ErrLimitExceeded {
		t.Fatalf("third acquire: got %v, want ErrLimitExceeded", err)
	}
	rel1()
	rel2()
	_, err = sse.Acquire(id)
	if err != nil {
		t.Fatalf("after release: %v", err)
	}
}
