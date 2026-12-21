package filmjson

import (
	"encoding/json"
	"fmt"
)

// StringArray scans film.genres / film.countries JSON (array of strings).
// Tolerates null and non-array JSON so one bad row does not fail reads.
type StringArray []string

func (s *StringArray) Scan(src any) error {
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
		return fmt.Errorf("filmjson.StringArray: unsupported type %T", src)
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
