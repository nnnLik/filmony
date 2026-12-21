package sse

import (
	"errors"
	"sync"

	"github.com/google/uuid"
)

// MaxStreamsPerUser matches Python utils.sse_limits.MAX_SSE_PER_USER.
const MaxStreamsPerUser = 2

// ErrLimitExceeded is returned when the user already has MaxStreamsPerUser open streams.
var ErrLimitExceeded = errors.New("too many event streams")

var (
	countsMu sync.Mutex
	counts   = map[uuid.UUID]int{}
)

// ResetLimitsForTests clears per-user counters.
func ResetLimitsForTests() {
	countsMu.Lock()
	counts = map[uuid.UUID]int{}
	countsMu.Unlock()
}

// Acquire reserves one SSE slot for userID. Call release when the stream ends.
func Acquire(userID uuid.UUID) (release func(), err error) {
	countsMu.Lock()
	defer countsMu.Unlock()
	if counts[userID] >= MaxStreamsPerUser {
		return nil, ErrLimitExceeded
	}
	counts[userID]++
	uid := userID
	return func() {
		countsMu.Lock()
		defer countsMu.Unlock()
		counts[uid]--
		if counts[uid] <= 0 {
			delete(counts, uid)
		}
	}, nil
}
