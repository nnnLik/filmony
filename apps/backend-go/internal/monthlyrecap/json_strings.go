package monthlyrecap

import (
	"math"
)

func jsonSafeFloat(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}
