package filmjson

import "encoding/json"

// MarshalStringArray JSON-encodes a string slice for film.genres / film.countries columns.
func MarshalStringArray(values []string) ([]byte, error) {
	out := values
	if out == nil {
		out = []string{}
	}
	return json.Marshal(out)
}
