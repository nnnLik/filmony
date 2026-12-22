package safeint_test

import (
	"math"
	"testing"

	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

func TestInt32FromInt(t *testing.T) {
	v, err := safeint.Int32FromInt(42)
	if err != nil || v != 42 {
		t.Fatalf("got %d err %v", v, err)
	}
	_, err = safeint.Int32FromInt(math.MaxInt32 + 1)
	if err == nil {
		t.Fatal("expected overflow error")
	}
}

func TestInt32FromAtoi(t *testing.T) {
	v, err := safeint.Int32FromAtoi("326")
	if err != nil || v != 326 {
		t.Fatalf("got %d err %v", v, err)
	}
}
