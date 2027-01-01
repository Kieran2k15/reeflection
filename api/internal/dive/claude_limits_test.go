package dive

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"
)

// A limiter whose clock the test moves
func testClaudeLimiter(now *time.Time) *claudeLimiter {
	l := newClaudeLimiter()
	l.now = func() time.Time { return *now }
	return l
}

// Each user has their own limit for each kind, it starts again the next (UTC) day, and everyone together has theirs
func TestClaudeLimiterDailyLimits(t *testing.T) {
	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	l := testClaudeLimiter(&now)
	ctx := context.Background()

	call := func(kind, user string, perUser int) error {
		release, err := l.start(ctx, kind, user, perUser)
		if err == nil {
			release()
		}
		return err
	}

	for i := range 3 {
		if err := call("reflection", "u1", 3); err != nil {
			t.Fatalf("call %d: %v", i+1, err)
		}
	}
	if err := call("reflection", "u1", 3); !errors.Is(err, errUserDailyLimit) {
		t.Fatalf("4th: got %v, want the user's daily limit", err)
	}

	// Another user, or another kind for the same user: their own counts
	if err := call("reflection", "u2", 3); err != nil {
		t.Errorf("another user: %v", err)
	}
	if err := call("scan", "u1", 3); err != nil {
		t.Errorf("another kind: %v", err)
	}

	// The next day starts again
	now = now.Add(14 * time.Hour)
	if err := call("reflection", "u1", 3); err != nil {
		t.Errorf("next day: %v", err)
	}

	// Everyone together: many users, one call each, up to claudeCallsPerDay
	now = now.Add(24 * time.Hour)
	for i := range claudeCallsPerDay {
		if err := call("reflection", fmt.Sprintf("user-%d", i), 3); err != nil {
			t.Fatalf("call %d of the day: %v", i+1, err)
		}
	}
	if err := call("reflection", "someone-new", 3); !errors.Is(err, errDailyLimit) {
		t.Fatalf("past %d: got %v, want everyone's daily limit", claudeCallsPerDay, err)
	}
}

// At most claudeCallsAtOnce happen at once; a request that ends while waiting isn't counted
func TestClaudeLimiterAtOnce(t *testing.T) {
	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	l := testClaudeLimiter(&now)

	var releases []func()
	for range claudeCallsAtOnce {
		release, err := l.start(context.Background(), "reflection", "u1", 10)
		if err != nil {
			t.Fatal(err)
		}
		releases = append(releases, release)
	}

	// All slots taken: the next waits, and gives up when its request ends
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := l.start(ctx, "reflection", "u1", 10); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want to give up when the request ended", err)
	}
	if got := l.users["reflection:u1"]; got != claudeCallsAtOnce {
		t.Errorf("counted %d, want %d (the one that gave up isn't)", got, claudeCallsAtOnce)
	}

	// A slot frees: the next goes ahead
	releases[0]()
	release, err := l.start(context.Background(), "reflection", "u1", 10)
	if err != nil {
		t.Fatalf("after a slot freed: %v", err)
	}
	release()
	releases[1]()
}

// The reflection endpoint answers 429 once the user's limit for the day is reached, without calling Claude
func TestReflectionDailyLimit(t *testing.T) {
	store, _ := testServer(true)
	reflector := &fakeReflector{}
	r := testReflectionRouter(store, reflector)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	diveID := store.dives[0].ID

	for i := range reflectionsPerUserPerDay {
		if w := testReflectionRequest(r, http.MethodPost, diveID); w.Code != http.StatusOK {
			t.Fatalf("reflection %d: got %d", i+1, w.Code)
		}
	}

	reflector.lastDive = Dive{}
	w := testReflectionRequest(r, http.MethodPost, diveID)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("past the limit: got %d, want 429: %s", w.Code, w.Body.String())
	}
	if reflector.lastDive.ID != "" {
		t.Error("Claude was asked past the limit")
	}
}

// The scan endpoint too
func TestScanDailyLimit(t *testing.T) {
	scanner := &fakeScanner{}
	_, r := testScanRouter(scanner)

	for i := range scansPerUserPerDay {
		if w := testScanPhoto(r, testJPEG); w.Code != http.StatusOK {
			t.Fatalf("scan %d: got %d", i+1, w.Code)
		}
	}

	w := testScanPhoto(r, testJPEG)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("past the limit: got %d, want 429: %s", w.Code, w.Body.String())
	}
	if scanner.calls != scansPerUserPerDay {
		t.Errorf("Claude was asked %d times, want %d", scanner.calls, scansPerUserPerDay)
	}
}
