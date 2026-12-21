package filmjson_test

import (
	"testing"

	"github.com/filmony/filmony/backend-go/internal/filmjson"
)

func TestStringArrayScanToleratesInvalidJSON(t *testing.T) {
	var arr filmjson.StringArray
	if err := arr.Scan([]byte(`{"not":"array"}`)); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(arr) != 0 {
		t.Fatalf("got %v, want empty slice", arr)
	}
}

func TestStringArrayScanValidArray(t *testing.T) {
	var arr filmjson.StringArray
	if err := arr.Scan([]byte(`["драма","комедия"]`)); err != nil {
		t.Fatal(err)
	}
	if len(arr) != 2 || arr[0] != "драма" {
		t.Fatalf("got %#v", []string(arr))
	}
}
