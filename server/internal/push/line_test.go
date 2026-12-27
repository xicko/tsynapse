package push

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func waitingFor(key string, life time.Duration) message {
	return message{Message: core.Message{Key: key, Title: wording.AsIs(key), ExpiresAt: time.Now().Add(life)}}
}

func chat(key string) message {
	made := waitingFor(key, time.Hour)
	made.GivesWay = true
	return made
}

func titles(waiting *line) string {
	var found []string
	for next, _, any := waiting.take(time.Now()); any; next, _, any = waiting.take(time.Now()) {
		found = append(found, next.Title.String())
	}
	return strings.Join(found, " ")
}

func TestAlarmsAlwaysHaveRoomAndGoFirst(t *testing.T) {
	t.Parallel()
	var waiting line
	var pushedOut []string
	for number := range yieldingSize + 3 {
		left, accepted := waiting.add(chat(strconv.Itoa(number)))
		if !accepted {
			t.Fatalf("chat message %d is refused", number)
		}
		for _, one := range left {
			pushedOut = append(pushedOut, one.Key)
		}
	}
	if !slices.Equal(pushedOut, []string{"0", "1", "2"}) {
		t.Fatalf("%v had to go, want the three oldest", pushedOut)
	}
	for number := range queueSize {
		if left, accepted := waiting.add(waitingFor("alarm "+strconv.Itoa(number), time.Hour)); !accepted || len(left) != 0 {
			t.Fatalf("alarm %d is refused or pushed %d others out", number, len(left))
		}
	}
	if _, accepted := waiting.add(waitingFor("one too many", time.Hour)); accepted {
		t.Fatal("the line has no end")
	}
	if next, _, _ := waiting.take(time.Now()); next.Key != "alarm 0" {
		t.Fatalf("%s is the first", next.Key)
	}
}

func TestANewerStateReplacesTheOneThatWaits(t *testing.T) {
	t.Parallel()
	var waiting line
	add := func(added message, title string) {
		added.Title = wording.AsIs(title)
		if left, accepted := waiting.add(added); !accepted || len(left) != 0 {
			t.Fatalf("%s was not taken as a replacement", title)
		}
	}
	add(waitingFor("device:n1", time.Hour), "offline")
	add(waitingFor("device:n2", time.Hour), "away")
	add(chat("chat"), "chat")
	add(waitingFor("device:n1", time.Hour), "online")
	add(waitingFor("chat", time.Hour), "important")
	if found := titles(&waiting); found != "online away important" {
		t.Fatalf("the line holds %q", found)
	}
}

func TestATriedMessageDoesNotReplaceANewerOne(t *testing.T) {
	t.Parallel()
	var waiting line
	waiting.add(waitingFor("one", time.Hour))
	waiting.add(waitingFor("two", time.Hour))
	tried, _, _ := waiting.take(time.Now())
	waiting.putBack(tried, false)
	tried, _, _ = waiting.take(time.Now())
	newer := waitingFor("one", time.Hour)
	newer.Title = wording.AsIs("newer")
	waiting.add(newer)
	waiting.putBack(tried, false)
	waiting.putBack(chat("three"), true)
	if found := titles(&waiting); found != "two newer three" {
		t.Fatalf("the line holds %q", found)
	}
}

func TestWhatIsOverIsNotTaken(t *testing.T) {
	t.Parallel()
	var waiting line
	waiting.add(waitingFor("over", 0))
	waiting.add(chat("chat"))
	waiting.add(waitingFor("useful", time.Hour))
	next, expired, found := waiting.take(time.Now())
	if !found || next.Key != "useful" || len(expired) != 1 || expired[0].Key != "over" {
		t.Fatalf("took %q, %d expired", next.Key, len(expired))
	}
}
