package deliveries

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/send"
	"github.com/xicko/tsynapse/server/internal/until"
)

type fakeSender func(ctx context.Context, parcel send.Parcel, report func(send.Progress)) (send.Way, error)

func (f fakeSender) SendTelling(ctx context.Context, parcel send.Parcel, report func(send.Progress)) (send.Way, error) {
	return f(ctx, parcel, report)
}

type heard struct {
	ID       string    `json:"id"`
	Progress *progress `json:"progress"`
	Ended    *ending   `json:"ended"`
}

type app struct {
	t     *testing.T
	input io.WriteCloser
	lines *bufio.Scanner
	ended chan struct{}
}

func start(t *testing.T, sender fakeSender) *app {
	t.Helper()
	input, said := io.Pipe()
	told, output := io.Pipe()
	a := &app{t: t, input: said, lines: bufio.NewScanner(told), ended: make(chan struct{})}
	go func() {
		defer close(a.ended)
		Run(t.Context(), sender, input, output, slog.New(slog.DiscardHandler))
		_ = output.Close()
	}()
	return a
}

func (a *app) say(line string) {
	a.t.Helper()
	if _, err := io.WriteString(a.input, line+"\n"); err != nil {
		a.t.Fatal(err)
	}
}

func (a *app) hears() heard {
	a.t.Helper()
	if !a.lines.Scan() {
		a.t.Fatal("the program says nothing more")
	}
	var line heard
	if err := json.Unmarshal(a.lines.Bytes(), &line); err != nil {
		a.t.Fatal(err)
	}
	return line
}

func (a *app) hearsEnd(id string, want ending) {
	a.t.Helper()
	line := a.hears()
	if line.ID != id || line.Ended == nil || *line.Ended != want {
		a.t.Fatalf("heard %+v, want the end of %s with %+v", line, id, want)
	}
}

func (a *app) leave() {
	a.t.Helper()
	if err := a.input.Close(); err != nil {
		a.t.Fatal(err)
	}
	<-a.ended
}

func TestAFileGoesAsTheAppSaysAndEachStepIsTold(t *testing.T) {
	t.Parallel()
	var sent send.Parcel
	app := start(t, func(_ context.Context, parcel send.Parcel, report func(send.Progress)) (send.Way, error) {
		sent = parcel
		report(send.Progress{Reading: true, Done: 4, Size: 9})
		report(send.Progress{Way: send.Direct, Size: 9})
		report(send.Progress{Way: send.Through, UploadID: "u1", Done: 3, Size: 9})
		report(send.Progress{Way: send.Direct, Done: 9, Size: 9})
		return send.Direct, nil
	})
	app.say("this is no line of the app")
	app.say(`{"begin":{"id":"one","request":"upload-1","path":"/work/a.jpg","name":"b.jpg","recipientId":"n4","keepSeconds":60,"folder":"day","group":{"key":"k","name":"Trip","count":2}}}`)
	for _, want := range []progress{{Step: reading, DoneBytes: 4}, {Step: straight}, {Step: through, DoneBytes: 3, UploadID: "u1"}, {Step: straight, DoneBytes: 9}} {
		if line := app.hears(); line.ID != "one" || line.Progress == nil || *line.Progress != want {
			t.Fatalf("heard %+v, want %+v", line, want)
		}
	}
	app.hearsEnd("one", ending{Way: "direct"})
	want := send.Parcel{
		Path: "/work/a.jpg", Name: "b.jpg", Recipient: send.Recipient{ID: "n4"}, Keep: time.Minute,
		Request: "upload-1", Folder: "day", Group: &send.Group{Key: "k", Name: "Trip", Count: 2},
	}
	if !reflect.DeepEqual(sent, want) {
		t.Fatalf("sent %+v, want %+v", sent, want)
	}
	app.leave()
}

func TestOneIsStoppedAndTheOtherGoesOn(t *testing.T) {
	t.Parallel()
	arrives := make(chan struct{})
	app := start(t, func(ctx context.Context, _ send.Parcel, _ func(send.Progress)) (send.Way, error) {
		select {
		case <-arrives:
			return send.Through, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	})
	app.say(`{"begin":{"id":"one"}}`)
	app.say(`{"begin":{"id":"two"}}`)
	app.say(`{"begin":{"id":"two"}}`)
	app.hearsEnd("two", ending{Problem: running})
	app.say(`{"stop":"one"}`)
	app.hearsEnd("one", ending{Problem: stopped})
	app.say(`{"stop":"one"}`)
	close(arrives)
	app.hearsEnd("two", ending{Way: "hub"})
	app.leave()
}

func TestAStoppedFileCanBeginAgainOnceItsEndIsTold(t *testing.T) {
	t.Parallel()
	app := start(t, func(ctx context.Context, _ send.Parcel, _ func(send.Progress)) (send.Way, error) {
		<-ctx.Done()
		return "", ctx.Err()
	})
	for range 20 {
		app.say(`{"begin":{"id":"one"}}`)
		app.say(`{"stop":"one"}`)
		app.hearsEnd("one", ending{Problem: stopped})
	}
	app.leave()
}

func TestAProblemSaysNoPlace(t *testing.T) {
	t.Parallel()
	app := start(t, func(context.Context, send.Parcel, func(send.Progress)) (send.Way, error) {
		return "", errors.New("read /home/somebody/a.jpg: it broke")
	})
	app.say(`{"begin":{"id":"one"}}`)
	app.hearsEnd("one", ending{Problem: "the connection did not hold"})
	app.leave()
}

func TestTheAppLeavesAndNothingStaysBehind(t *testing.T) {
	t.Parallel()
	began, withdrawn := make(chan struct{}), make(chan struct{})
	app := start(t, func(ctx context.Context, _ send.Parcel, _ func(send.Progress)) (send.Way, error) {
		close(began)
		<-ctx.Done()
		close(withdrawn)
		return "", ctx.Err()
	})
	app.say(`{"begin":{"id":"one"}}`)
	<-began
	go func() {
		for app.lines.Scan() {
			continue
		}
	}()
	app.leave()
	select {
	case <-withdrawn:
	default:
		t.Fatal("the program ended before the offer was withdrawn")
	}
}

func TestNothingIsLeftWhenTheProgramEndsAsAFileBegins(t *testing.T) {
	t.Parallel()
	for range 200 {
		ctx, end := context.WithCancel(t.Context())
		input, said := io.Pipe()
		left := 0
		sender := fakeSender(func(ctx context.Context, _ send.Parcel, _ func(send.Progress)) (send.Way, error) {
			left++
			<-ctx.Done()
			left--
			return "", ctx.Err()
		})
		go func() {
			_, _ = io.WriteString(said, `{"begin":{"id":"one"}}`+"\n")
			_ = said.Close()
		}()
		go end()
		Run(ctx, sender, input, io.Discard, slog.New(slog.DiscardHandler))
		if left != 0 {
			t.Fatal("a file is still on its way")
		}
		_ = input.Close()
	}
}

func TestQuickProgressIsToldAFewTimesASecond(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		var told []progress
		teller := &teller{say: func(now progress) { told = append(told, now) }}
		const size = 1000
		for done := int64(1); done <= size; done++ {
			teller.tell(send.Progress{Way: send.Direct, Done: done, Size: size})
			until.StillAfter(time.Millisecond)
		}
		if len(told) != size/100+1 || told[0].DoneBytes != 1 || told[len(told)-1].DoneBytes != size {
			t.Fatalf("told %d times: %+v", len(told), told)
		}
	})
}
