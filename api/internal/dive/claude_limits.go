package dive

// Limits on Claude calls (reflections and logbook scans), which are paid for on REEFlection's Anthropic key

import (
	"context"
	"errors"
	"sync"
	"time"
)

const (
	reflectionsPerUserPerDay = 20  // Max number of reflections per day
	scansPerUserPerDay       = 50  // limit for logbook scans
	claudeCallsPerDay        = 500 // global usage limit
	claudeCallsAtOnce        = 2   // concurrent requests
)

var (
	errUserDailyLimit = errors.New("daily limit reached for user")
	errDailyLimit     = errors.New("global daily limit reached")
)

type claudeLimiter struct {
	mu    sync.Mutex
	day   string         // the UTC day the counts are for, ex. "2026-12-31". A new day starts them again
	users map[string]int // calls today, by kind and user, ex. "reflection:<user ID>"
	total int            // calls today, everyone together
	slots chan struct{}  // calls happening now, at most claudeCallsAtOnce
	now   func() time.Time
}

func newClaudeLimiter() *claudeLimiter {
	return &claudeLimiter{users: map[string]int{}, slots: make(chan struct{}, claudeCallsAtOnce), now: time.Now}
}

// Counts a call of kind (ex. "reflection") for a user who may make perUser a day, then waits for a free slot. Call
// release once the call is done. An error means don't make it: a limit is reached (errUserDailyLimit,
// errDailyLimit), or the request ended while waiting (the call isn't counted then, since it wasn't made)
func (l *claudeLimiter) start(ctx context.Context, kind, userID string, perUser int) (release func(), err error) {

	key := kind + ":" + userID

	l.mu.Lock()

	today := l.now().UTC().Format(time.DateOnly)

	// Reset if the day flipped over
	if today != l.day {
		l.day, l.users, l.total = today, map[string]int{}, 0
	}

	// Check limits for this user, and globally
	// If either exceed limit, set error
	switch {
	case l.users[key] >= perUser:
		err = errUserDailyLimit
	case l.total >= claudeCallsPerDay:
		err = errDailyLimit
	default:
		// Increment the totals
		l.users[key]++
		l.total++
	}

	day := l.day

	l.mu.Unlock()

	// Return error if limits are exceeded
	if err != nil {
		return nil, err
	}

	// Restrict concurrent requests
	select {

	case l.slots <- struct{}{}:
		return func() { <-l.slots }, nil

	case <-ctx.Done():

		l.mu.Lock()

		if l.day == day {
			l.users[key]--
			l.total--
		}

		l.mu.Unlock()

		return nil, ctx.Err()
	}
}
