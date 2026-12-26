package gathering

import (
	"slices"
	"strconv"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

const settle = 5 * time.Second

var pace = Pace{Longest: time.Minute, Keep: 10 * time.Minute}

type sent struct {
	mutex sync.Mutex
	texts []string
}

func (s *sent) note(key string, count *int) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.texts = append(s.texts, key+strconv.Itoa(*count))
}

func (s *sent) want(t *testing.T, texts ...string) {
	t.Helper()
	synctest.Wait()
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if !slices.Equal(s.texts, texts) {
		t.Fatalf("sent %v, want %v", s.texts, texts)
	}
}

func one(count *int) time.Duration {
	*count++
	return settle
}

func TestSomeThingsCannotWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var found sent
		gatherer := New(pace, found.note)
		firstAtOnce := func(count *int) time.Duration {
			*count++
			return time.Duration(*count-1) * time.Second
		}
		gatherer.Add("a", firstAtOnce)
		found.want(t, "a1")
		gatherer.Add("a", firstAtOnce)
		gatherer.Add("a", firstAtOnce)
		found.want(t, "a1")
		synctest.Sleep(2 * time.Second)
		found.want(t, "a1", "a3")
	})
}

func TestWhatComesTogetherIsSentOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var found sent
		gatherer := New(pace, found.note)
		for range 3 {
			gatherer.Add("a", one)
			synctest.Sleep(settle - time.Millisecond)
		}
		gatherer.Add("b", one)
		found.want(t)
		synctest.Sleep(time.Millisecond)
		found.want(t, "a3")
		synctest.Sleep(settle)
		found.want(t, "a3", "b1")
	})
}

func TestAStreamThatNeverSettlesIsSentEveryMinute(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var found sent
		gatherer := New(pace, found.note)
		for range 112 {
			gatherer.Add("a", one)
			synctest.Sleep(1100 * time.Millisecond)
		}
		synctest.Sleep(settle)
		found.want(t, "a55", "a110", "a112")
	})
}

func TestTheTallyGoesOnUntilNothingCameForAWhile(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var found sent
		gatherer := New(pace, found.note)
		for _, pause := range []time.Duration{pace.Keep, pace.Keep + settle + time.Millisecond, settle} {
			gatherer.Add("a", one)
			synctest.Sleep(pause)
		}
		found.want(t, "a1", "a2", "a1")
		synctest.Sleep(pace.Keep)
		if len(gatherer.open) != 0 {
			t.Fatal("a tally is kept for ever")
		}
	})
}

func TestTheEndSendsWhatIsLeft(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var found sent
		gatherer := New(pace, found.note)
		gatherer.Add("sent", one)
		synctest.Sleep(settle)
		found.want(t, "sent1")
		gatherer.Add("left", one)
		gatherer.End()
		found.want(t, "sent1", "left1")
		gatherer.Add("late", one)
		found.want(t, "sent1", "left1", "late1")
		synctest.Sleep(time.Hour)
		gatherer.End()
		found.want(t, "sent1", "left1", "late1")
	})
}
