// Package safeint provides bounded conversions for SQL int4 / int32 parameters.
package safeint

import (
	"fmt"
	"math"
	"strconv"
)

// Int32FromInt converts a platform int when it fits PostgreSQL int4.
func Int32FromInt(n int) (int32, error) {
	if n < math.MinInt32 || n > math.MaxInt32 {
		return 0, fmt.Errorf("integer %d out of int32 range", n)
	}
	return int32(n), nil
}

// Int32FromAtoi parses a decimal string into int32.
func Int32FromAtoi(s string) (int32, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	return Int32FromInt(n)
}

// Int32s converts a slice when every element fits int32.
func Int32s(ids []int) ([]int32, error) {
	out := make([]int32, len(ids))
	for i, id := range ids {
		v, err := Int32FromInt(id)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}
