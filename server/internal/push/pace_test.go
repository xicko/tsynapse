package push

import (
	"log/slog"
	"net/http"
	"testing"
	"testing/synctest"
	"time"
)

func TestRetryDelays(t *testing.T) {
	now := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	unavailable := func(header string) error {
		return &failure{status: http.StatusServiceUnavailable, retryAfter: header}
	}
	for name, testCase := range map[string]struct {
		attempt int
		err     error
		want    time.Duration
	}{
		"first":              {1, unavailable(""), 10 * time.Second},
		"second":             {2, unavailable(""), 20 * time.Second},
		"third":              {3, unavailable(""), 40 * time.Second},
		"last":               {4, unavailable(""), 0},
		"seconds":            {1, unavailable("90"), 90 * time.Second},
		"shorter than ours":  {1, unavailable("1"), 10 * time.Second},
		"date":               {1, unavailable(now.Add(2 * time.Minute).Format(http.TimeFormat)), 2 * time.Minute},
		"past date":          {1, unavailable(now.Add(-time.Hour).Format(http.TimeFormat)), 10 * time.Second},
		"garbage":            {1, unavailable("soon"), 10 * time.Second},
		"negative":           {1, unavailable("-5"), 10 * time.Second},
		"longer than we do":  {1, unavailable("601"), 0},
		"overflowing":        {1, unavailable("99999999999999999999"), 10 * time.Second},
		"quota":              {1, &failure{status: http.StatusTooManyRequests, leastDelay: time.Minute}, time.Minute},
		"unreachable":        {1, &failure{cause: http.ErrHandlerTimeout}, 10 * time.Second},
		"refused":            {1, &failure{status: http.StatusBadRequest}, 0},
		"redirected":         {1, &failure{status: http.StatusMovedPermanently}, 0},
		"not from a service": {1, http.ErrBodyNotAllowed, 0},
	} {
		t.Run(name, func(t *testing.T) {
			delay, again := defaultPace.next(testCase.attempt, testCase.err, now)
			if again != (testCase.want > 0) || delay < testCase.want || delay > testCase.want*5/4 {
				t.Fatalf("next() = %v, %v, want %v with at most a quarter more", delay, again, testCase.want)
			}
		})
	}
}

func TestQuotaWithoutRetryAfterWaitsAMinute(t *testing.T) {
	t.Parallel()
	fake := newFakeFCM(t)
	fake.answer = func(fcmMessage, int) reply { return refusal(http.StatusTooManyRequests, "QUOTA_EXCEEDED") }
	sender, err := openFCM(t.Context(), newClient(time.Minute), fake.server.URL, fake.credentials(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	delay, again := defaultPace.next(1, sender.send(t.Context(), "phone", message{}), time.Now())
	if !again || delay < time.Minute {
		t.Fatalf("next() = %v, %v", delay, again)
	}
}

func TestWaitingForARetryEndsWithTheHub(t *testing.T) {
	for name, testCase := range map[string]struct {
		retryAfter string
		stopAfter  time.Duration
		attempts   int
	}{
		"due during the drain": {"10", 5 * time.Second, 2},
		"due after the drain":  {"60", 5 * time.Second, 1},
		"never stopped":        {"60", time.Hour, 2},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				stopping := make(chan struct{})
				waiting := &courier{logger: slog.New(slog.DiscardHandler), now: time.Now, pace: defaultPace, stopping: stopping, lanes: newLanes(1)}
				time.AfterFunc(testCase.stopAfter, func() { close(stopping) })
				attempts := 0
				started := time.Now()
				waiting.deliver(t.Context(), target{}, message{}, func() error {
					attempts++
					if attempts > 1 {
						return nil
					}
					return &failure{status: http.StatusTooManyRequests, retryAfter: testCase.retryAfter}
				})
				if attempts != testCase.attempts {
					t.Fatalf("tried %d times in %v, want %d", attempts, time.Since(started), testCase.attempts)
				}
				if attempts == 1 && time.Since(started) != testCase.stopAfter {
					t.Fatalf("gave up after %v, want at once", time.Since(started))
				}
				time.Sleep(2 * time.Hour)
			})
		})
	}
}

func TestLanesAreBounded(t *testing.T) {
	bounded := newLanes(2)
	release := make(chan struct{})
	started := make(chan struct{})
	done := make(chan int, 4)
	busy, free := target{deviceID: "busy"}, target{deviceID: "free"}

	bounded.add(busy, func() { close(started); <-release; done <- 1 })
	<-started
	if !bounded.add(busy, func() { done <- 2 }) || !bounded.add(busy, func() { done <- 3 }) {
		t.Fatal("a lane with room refused work")
	}
	if bounded.add(busy, func() { done <- 4 }) {
		t.Fatal("a full lane took more work")
	}
	if !bounded.add(free, func() {}) {
		t.Fatal("a full lane closed another one")
	}
	close(release)
	bounded.wait()
	for want := range 3 {
		if got := <-done; got != want+1 {
			t.Fatalf("work %d ran in place %d", got, want+1)
		}
	}
	if len(bounded.waiting) != 0 {
		t.Fatalf("%d idle lanes are kept", len(bounded.waiting))
	}
}
