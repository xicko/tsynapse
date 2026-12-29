package news

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/until"
)

type answer func(ctx context.Context, asked []topic) ([]piece, []topic)

type office struct {
	desk  *desk
	stop  context.CancelFunc
	ended chan struct{}

	mutex  sync.Mutex
	answer answer
	stored []piece
	asked  [][]topic
	shown  []Message
}

func openOffice(t *testing.T) *office {
	t.Helper()
	o := &office{}
	o.answer = o.readStored
	o.desk = newDesk(func(ctx context.Context, asked []topic) ([]piece, []topic) {
		o.mutex.Lock()
		o.asked = append(o.asked, asked)
		answer := o.answer
		o.mutex.Unlock()
		return answer(ctx, asked)
	}, func(message Message) error {
		o.mutex.Lock()
		defer o.mutex.Unlock()
		o.shown = append(o.shown, message)
		return nil
	})
	o.start(t)
	return o
}

func (o *office) start(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	o.stop, o.ended = stop, make(chan struct{})
	go func() {
		defer close(o.ended)
		_ = o.desk.run(ctx)
	}()
}

func (o *office) close() {
	o.stop()
	<-o.ended
}

func (o *office) readStored(context.Context, []topic) ([]piece, []topic) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	messages := o.stored
	o.stored = nil
	return messages, nil
}

func (o *office) answersWith(answer answer) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.answer = answer
}

func (o *office) store(title string) {
	o.mutex.Lock()
	o.stored = append(o.stored, piece{Message: Message{Title: title, Body: "text"}, source: "phone: Chat"})
	o.mutex.Unlock()
	o.desk.receive(events.NoteCreated)
}

func (o *office) questions() [][]topic {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return slices.Clone(o.asked)
}

func (o *office) messages() []Message {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return slices.Clone(o.shown)
}

func (o *office) titles() []string {
	titles := []string{}
	for _, message := range o.messages() {
		titles = append(titles, message.Title)
	}
	return titles
}

func later(duration time.Duration) {
	until.StillAfter(duration)
}

func TestAMessageIsShownSoonAndOtherEventsAskForNothing(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		o := openOffice(t)
		defer o.close()
		o.desk.receive(events.DeviceUpdated)
		later(time.Minute)
		if len(o.questions()) != 0 {
			t.Fatalf("asked for %v", o.questions())
		}
		o.store("one")
		later(600 * time.Millisecond)
		if want := []Message{{Title: "one", Body: "text"}}; !slices.Equal(o.messages(), want) {
			t.Fatalf("shown %v, want %v", o.messages(), want)
		}
		if len(o.questions()) != 1 || !slices.Equal(o.questions()[0], []topic{notes}) {
			t.Fatalf("asked for %v, want the notes once", o.questions())
		}
	})
}

func TestAFloodBecomesOneMessageAndOneQuestionAtATime(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		o := openOffice(t)
		defer o.close()
		for sent := range 100 {
			o.store(fmt.Sprintf("note %d", sent))
			later(100 * time.Millisecond)
		}
		later(20 * time.Second)
		if len(o.questions()) > 4 || len(o.messages()) != len(o.questions()) {
			t.Fatalf("asked %d times and showed %v", len(o.questions()), o.messages())
		}
		if want := (Message{Title: "phone: Chat", Body: "50 new messages"}); o.messages()[1] != want {
			t.Fatalf("shown %v, want %v", o.messages()[1], want)
		}
	})
}

func TestACodeDoesNotWaitForTheNextRound(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		o := openOffice(t)
		defer o.close()
		o.store("note")
		later(time.Second)
		o.mutex.Lock()
		o.stored = append(o.stored, piece{Message: Message{Title: "482 913"}, urgent: true})
		o.mutex.Unlock()
		o.desk.hurry()
		later(time.Millisecond)
		if want := []string{"note", "482 913"}; !slices.Equal(o.titles(), want) {
			t.Fatalf("shown %v, want %v", o.titles(), want)
		}
	})
}

func TestThreeMessagesAreShownOneByOne(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		o := openOffice(t)
		defer o.close()
		for _, title := range []string{"one", "two", "three"} {
			o.store(title)
		}
		later(time.Second)
		if want := []string{"one", "two", "three"}; !slices.Equal(o.titles(), want) {
			t.Fatalf("shown %v, want %v", o.titles(), want)
		}
	})
}

func TestASlowHubIsNotAskedAgainBeforeItAnswered(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		o := openOffice(t)
		defer o.close()
		answered := make(chan struct{})
		o.answersWith(func(context.Context, []topic) ([]piece, []topic) {
			<-answered
			return nil, nil
		})
		o.store("one")
		later(time.Second)
		o.store("two")
		later(time.Minute)
		if len(o.questions()) != 1 {
			t.Fatalf("asked %d times", len(o.questions()))
		}
		close(answered)
		later(6 * time.Second)
		if len(o.questions()) != 2 {
			t.Fatalf("asked %d times, want the second message to be asked for", len(o.questions()))
		}
	})
}

func TestWhatAHubCouldNotSayIsAskedAgainMoreAndMoreSlowly(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		o := openOffice(t)
		defer o.close()
		o.answersWith(func(_ context.Context, asked []topic) ([]piece, []topic) {
			if slices.Contains(asked, notes) {
				return []piece{{Message: Message{Title: "job", Body: "done"}}}, []topic{notes}
			}
			return nil, nil
		})
		o.store("late")
		later(5 * time.Minute)
		if tries := len(o.questions()); tries < 6 || tries > 9 {
			t.Fatalf("asked %d times in 5 minutes", tries)
		}
		o.answersWith(o.readStored)
		later(time.Minute)
		if titles := o.titles(); titles[len(titles)-1] != "late" {
			t.Fatalf("shown %v, want the late one at the end", titles)
		}
		before := len(o.questions())
		later(time.Hour)
		if len(o.questions()) != before {
			t.Fatal("a hub that answered was asked again for nothing")
		}
	})
}

func TestAListThatAlwaysFailsDoesNotDelayTheOthers(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		o := openOffice(t)
		defer o.close()
		broken := 0
		o.answersWith(func(ctx context.Context, asked []topic) ([]piece, []topic) {
			messages, _ := o.readStored(ctx, asked)
			if slices.Contains(asked, approvals) {
				broken++
				return messages, []topic{approvals}
			}
			return messages, nil
		})
		o.desk.receive(events.Ready)
		later(10 * time.Minute)
		for number := range 20 {
			o.store(fmt.Sprintf("note %d", number))
			o.desk.receive(events.AgentApprovalUpdated)
			later(betweenRounds + gathering)
			if len(o.messages()) != number+1 {
				t.Fatalf("note %d was not shown after %v", number, betweenRounds+gathering)
			}
			later(57 * time.Second)
		}
		if broken < 25 || broken > 40 {
			t.Fatalf("the broken list was asked for %d times in half an hour", broken)
		}
	})
}

func TestANewLinkAsksAgainForWhatFailed(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		o := openOffice(t)
		o.answersWith(func(_ context.Context, asked []topic) ([]piece, []topic) { return nil, asked })
		o.desk.receive(events.Ready)
		later(10 * time.Minute)
		o.close()
		o.answersWith(o.readStored)
		o.store("missed")
		o.start(t)
		defer o.close()
		o.desk.receive(events.Ready)
		synctest.Wait()
		if want := []string{"missed"}; !slices.Equal(o.titles(), want) {
			t.Fatalf("shown %v, want %v", o.titles(), want)
		}
		before := len(o.questions())
		later(time.Hour)
		if len(o.questions()) != before {
			t.Fatal("a hub that answered was asked again for nothing")
		}
	})
}

func TestAfterAGapEverythingIsAskedAtOnce(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		o := openOffice(t)
		o.close()
		o.store("missed")
		o.start(t)
		defer o.close()
		o.desk.receive(events.Ready)
		synctest.Wait()
		if len(o.questions()) != 1 || !slices.Equal(o.questions()[0], topics) {
			t.Fatalf("asked for %v, want everything", o.questions())
		}
		if want := []string{"missed"}; !slices.Equal(o.titles(), want) {
			t.Fatalf("shown %v, want %v", o.titles(), want)
		}
	})
}

func TestWhatWasReadIsShownAlsoWhenTheLinkBreaksMeanwhile(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		o := openOffice(t)
		o.answersWith(func(ctx context.Context, _ []topic) ([]piece, []topic) {
			<-ctx.Done()
			return []piece{{Message: Message{Title: "already counted as read"}}}, []topic{files}
		})
		o.store("one")
		later(time.Second)
		o.close()
		if want := []string{"already counted as read"}; !slices.Equal(o.titles(), want) {
			t.Fatalf("shown %v, want %v", o.titles(), want)
		}
	})
}

func TestADeskWithoutAReaderEnds(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		closed := errors.New("the pipe is closed")
		desk := newDesk(func(context.Context, []topic) ([]piece, []topic) {
			return []piece{{Message: Message{Title: "one"}}}, nil
		}, func(Message) error { return closed })
		desk.receive(events.Ready)
		if err := desk.run(t.Context()); !errors.Is(err, closed) || !errors.Is(desk.broken, closed) {
			t.Fatalf("run() = %v, want %v", err, closed)
		}
	})
}
