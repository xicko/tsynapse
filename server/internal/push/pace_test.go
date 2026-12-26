package push

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/until"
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
		"sixth":              {6, unavailable(""), 5 * time.Minute},
		"after a day":        {1000, unavailable(""), 5 * time.Minute},
		"seconds":            {1, unavailable("90"), 90 * time.Second},
		"shorter than ours":  {1, unavailable("1"), 10 * time.Second},
		"date":               {1, unavailable(now.Add(2 * time.Minute).Format(http.TimeFormat)), 2 * time.Minute},
		"past date":          {1, unavailable(now.Add(-time.Hour).Format(http.TimeFormat)), 10 * time.Second},
		"garbage":            {1, unavailable("soon"), 10 * time.Second},
		"negative":           {1, unavailable("-5"), 10 * time.Second},
		"longer than we do":  {1, unavailable("601"), 601 * time.Second},
		"for a day":          {1, unavailable("86400"), time.Hour},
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
	delay, again := defaultPace.next(1, sender.send(t.Context(), fcmMessage{Token: "phone"}), time.Now())
	if !again || delay < time.Minute {
		t.Fatalf("next() = %v, %v", delay, again)
	}
}

func waitingCourier(stopping <-chan struct{}) *courier {
	return newCourier(context.Background(), nil, slog.New(slog.DiscardHandler), time.Now, defaultPace, newLedger(time.Now), stopping)
}

func soon(key string) message {
	return message{Message: core.Message{Key: key, ExpiresAt: time.Now().Add(24 * time.Hour)}}
}

func (c *courier) serveWith(t *testing.T, send func(message) error) {
	t.Helper()
	c.lanes.serve = func(key target, alarm <-chan struct{}) { c.serve(t.Context(), key, alarm, send) }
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
				waiting := waitingCourier(stopping)
				time.AfterFunc(testCase.stopAfter, func() { close(stopping) })
				attempts := 0
				started := time.Now()
				waiting.serveWith(t, func(message) error {
					attempts++
					if attempts > 1 {
						return nil
					}
					return &failure{status: http.StatusTooManyRequests, retryAfter: testCase.retryAfter}
				})
				waiting.enqueue(target{}, soon("one"))
				waiting.lanes.wait()
				if attempts != testCase.attempts {
					t.Fatalf("tried %d times in %v, want %d", attempts, time.Since(started), testCase.attempts)
				}
				if attempts == 1 && time.Since(started) != testCase.stopAfter {
					t.Fatalf("gave up after %v, want at once", time.Since(started))
				}
				until.StillAfter(2 * time.Hour)
			})
		})
	}
}

func TestAnOutageCostsNoMessageAndKeepsTheOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		waiting := waitingCourier(nil)
		back := time.Now().Add(time.Hour)
		attempts := 0
		var delivered []string
		waiting.serveWith(t, func(outgoing message) error {
			attempts++
			if time.Now().Before(back) {
				return &failure{cause: http.ErrServerClosed}
			}
			delivered = append(delivered, outgoing.Key)
			return nil
		})
		var want []string
		for number := range 30 {
			key := strconv.Itoa(number)
			want = append(want, key)
			waiting.enqueue(target{}, soon(key))
		}
		waiting.lanes.wait()
		if !slices.Equal(delivered, want) {
			t.Fatalf("delivered %v", delivered)
		}
		if late := time.Since(back); late > 7*time.Minute {
			t.Errorf("the first message left %v after the outage", late)
		}
		if tests := attempts - len(want); tests > 20 {
			t.Errorf("an hour without the server cost %d attempts", tests)
		}
	})
}

type arrivals struct {
	mutex sync.Mutex
	keys  []string
}

func (a *arrivals) add(key string) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.keys = append(a.keys, key)
}

func (a *arrivals) list() []string {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return slices.Clone(a.keys)
}

func TestAnAlarmDuringAnOutageIsTriedAtOnce(t *testing.T) {
	for name, testCase := range map[string]struct {
		failed   error
		givesWay bool
		waits    bool
	}{
		"the network is away":     {&failure{cause: http.ErrServerClosed}, false, false},
		"the server named a time": {&failure{status: http.StatusTooManyRequests, retryAfter: "3000"}, false, true},
		"it is a chat message":    {&failure{cause: http.ErrServerClosed}, true, true},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				waiting := waitingCourier(nil)
				back := time.Now().Add(50 * time.Minute)
				var delivered arrivals
				waiting.serveWith(t, func(outgoing message) error {
					if time.Now().Before(back) {
						return testCase.failed
					}
					delivered.add(outgoing.Key)
					return nil
				})
				chat := soon("chat")
				chat.GivesWay = true
				waiting.enqueue(target{}, chat)
				until.StillAfter(50*time.Minute + time.Millisecond)
				before := len(delivered.list())
				added := soon("alarm")
				added.GivesWay = testCase.givesWay
				waiting.enqueue(target{}, added)
				synctest.Wait()
				if waited := len(delivered.list()) == before; waited != testCase.waits {
					t.Errorf("waited = %v, want %v", waited, testCase.waits)
				}
				waiting.lanes.wait()
				if found := delivered.list(); len(found) != 2 {
					t.Errorf("delivered %v", found)
				}
			})
		})
	}
}

func TestAMessageThatAlwaysFailsHoldsUpNobodyForLong(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		waiting := waitingCourier(nil)
		started := time.Now()
		delivered := map[string]time.Duration{}
		attempts := 0
		waiting.serveWith(t, func(outgoing message) error {
			if outgoing.Key == "bad" {
				attempts++
				return &failure{status: http.StatusInternalServerError}
			}
			delivered[outgoing.Key] = time.Since(started)
			return nil
		})
		bad := soon("bad")
		bad.ExpiresAt = started.Add(time.Hour)
		waiting.enqueue(target{}, bad)
		waiting.enqueue(target{}, soon("good"))
		waiting.lanes.wait()
		if took, found := delivered["good"]; !found || took > 4*time.Minute {
			t.Errorf("the message behind it arrived after %v, %v", took, found)
		}
		if took := time.Since(started); took < time.Hour || took > time.Hour+7*time.Minute {
			t.Errorf("the bad message was tried for %v and %d times", took, attempts)
		}
	})
}

func TestIdleLanesAreNotKept(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		waiting := waitingCourier(nil)
		release := make(chan struct{})
		var sent arrivals
		waiting.serveWith(t, func(outgoing message) error {
			if outgoing.Key == "busy" {
				<-release
			}
			sent.add(outgoing.Key)
			return nil
		})
		waiting.enqueue(target{deviceID: "busy"}, soon("busy"))
		waiting.enqueue(target{deviceID: "busy"}, soon("behind"))
		waiting.enqueue(target{deviceID: "free"}, soon("free"))
		synctest.Wait()
		if found := sent.list(); !slices.Equal(found, []string{"free"}) {
			t.Errorf("sent %v while one target is busy", found)
		}
		close(release)
		waiting.lanes.wait()
		if found := sent.list(); !slices.Equal(found, []string{"free", "busy", "behind"}) || len(waiting.lanes.open) != 0 {
			t.Errorf("sent %v, %d idle lanes are kept", found, len(waiting.lanes.open))
		}
	})
}
