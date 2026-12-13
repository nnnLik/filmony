package monthlyrecap

import (
	"encoding/json"
	"fmt"
	"math"
)

// stringJSONArray scans film.genres / film.countries JSON (array of strings).
// Tolerates null and non-array JSON so one bad row does not fail the whole recap.
type stringJSONArray []string

func (s *stringJSONArray) Scan(src any) error {
	if src == nil {
		*s = nil
		return nil
	}
	var raw []byte
	switch v := src.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("stringJSONArray: unsupported type %T", src)
	}
	if len(raw) == 0 || string(raw) == "null" {
		*s = nil
		return nil
	}
	var arr []string
	if err := json.Unmarshal(raw, &arr); err != nil {
		*s = []string{}
		return nil
	}
	*s = arr
	return nil
}

func jsonSafeFloat(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}