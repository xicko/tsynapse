package news

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

const (
	me    = `{"deviceId":"desk"}`
	empty = `{"items":[]}`
)

type fakeHub struct {
	answers map[string]string
	asked   []string
}

func (h *fakeHub) Read(_ context.Context, path string, query url.Values, result any) error {
	h.asked = append(h.asked, path+"?"+query.Encode())
	answer, found := h.answers[path]
	if !found {
		return fmt.Errorf("the hub answered %s with 503", path)
	}
	return json.Unmarshal([]byte(answer), result)
}

type desktop struct {
	t      *testing.T
	hub    *fakeHub
	logs   bytes.Buffer
	reader *reader
}

func newDesktop(t *testing.T) *desktop {
	t.Helper()
	d := &desktop{t: t, hub: &fakeHub{answers: map[string]string{
		"/me":              me,
		"/devices":         `{"items":[{"id":"phone","displayName":"My phone"}]}`,
		"/notifications":   empty,
		"/notes":           empty,
		"/files":           empty,
		"/jobs":            empty,
		"/agent-approvals": empty,
	}}}
	d.reader = newReader(d.hub, slog.New(slog.NewTextHandler(&d.logs, nil)))
	return d
}

func (d *desktop) reads(want ...Message) {
	d.t.Helper()
	messages, failed := d.reader.read(d.t.Context(), topics)
	if len(failed) != 0 || !slices.Equal(messages, want) {
		d.t.Fatalf("read %v and failed %v, want %v", messages, failed, want)
	}
}

func TestWhatWasThereBeforeIsNotNews(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.hub.answers["/notes"] = `{"items":[{"id":"1","deviceId":"phone","deviceName":"phone","body":"An old one"}]}`
	d.reads()
	d.reads()
}

func TestANoteOfThisComputerIsNotShownHere(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	d.hub.answers["/notes"] = `{"items":[
		{"id":"2","deviceId":"desk","deviceName":"desk","body":"Written here"},
		{"id":"1","deviceId":"phone","deviceName":"phone.example.ts.net","body":"Buy milk"}]}`
	d.hub.answers["/files"] = `{"items":[{"id":"4","deviceId":"desk","name":"mine.txt"},{"id":"3","deviceId":"phone","name":"photo.jpg"}]}`
	d.reads(Message{"phone", "Buy milk"}, Message{"New file", "photo.jpg"})
	d.reads()
}

func TestAFileForAnotherComputerIsNotShownHere(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	d.hub.answers["/files"] = `{"items":[
		{"id":"3","deviceId":"phone","recipientId":"laptop","name":"for the laptop.txt"},
		{"id":"2","deviceId":"phone","recipientId":"desk","name":"for this one.txt"},
		{"id":"1","deviceId":"phone","name":"for everyone.txt"}]}`
	d.reads(Message{"New file", "for this one.txt"}, Message{"New file", "for everyone.txt"})
}

func TestNothingIsShownWhileItIsUnknownWhichComputerThisIs(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	d.hub.answers["/notes"] = `{"items":[{"id":"1","deviceId":"desk","deviceName":"desk","body":"Written here"}]}`
	delete(d.hub.answers, "/me")
	if messages, failed := d.reader.read(t.Context(), topics); len(messages) != 0 || !slices.Equal(failed, []topic{notes}) {
		t.Fatalf("read %v and failed %v", messages, failed)
	}
	d.hub.answers["/me"] = me
	d.reads()
}

func TestANotificationNamesItsDeviceAndApp(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	d.hub.answers["/notifications"] = `{"items":[
		{"id":"3","deviceId":"desk","appId":"com.example.chat","title":"Kim","body":"From here"},
		{"id":"2","deviceId":"gone","appId":"com.example.mail","title":"","body":"Only a body"},
		{"id":"1","deviceId":"phone","appId":"com.example.chat","appName":"Chat","title":"Kim","body":"Hello"}]}`
	d.reads(Message{"com.example.mail", "Only a body"}, Message{"My phone: Chat", "Kim · Hello"})
}

func TestAFinishedReminderIsShownOnce(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	run := func(kind, id, status, finished string) {
		d.hub.answers["/jobs"] = fmt.Sprintf(`{"items":[{"id":"0","name":"never ran","kind":"reminder","parameters":{"message":"no"}},
			{"id":"1","name":"Water the plants","kind":%q,"parameters":{"message":"The ones in the kitchen"},
			"lastRun":{"id":%q,"status":%q,"message":"12 days left"%s}}]}`, kind, id, status, finished)
	}
	const finished = `,"finishedAt":"2026-01-02T03:04:05Z"`
	run("reminder", "run-1", "succeeded", finished)
	d.reads()
	run("reminder", "run-2", "running", "")
	d.reads()
	run("reminder", "run-2", "succeeded", finished)
	d.reads(Message{"Water the plants", "The ones in the kitchen"})
	d.reads()
	run("day_count", "run-3", "succeeded", finished)
	d.reads(Message{"Water the plants", "12 days left"})
	run("day_count", "run-4", "failed", finished)
	d.reads()
	run("health_check", "run-5", "succeeded", finished)
	d.reads()
}

func TestAnApprovalNamesTheToolAndNotWhatTheAgentWantsToRun(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	d.hub.answers["/agent-approvals"] = `{"items":[{"id":"1","tool":"Bash","summary":"curl https://example.com/?key=secret"}]}`
	d.reads(Message{"An agent needs your approval", "It wants to use Bash"})
	if last := d.hub.asked[len(d.hub.asked)-1]; last != "/agent-approvals?limit=100&status=pending" {
		t.Fatalf("asked for %s, want only the pending ones", last)
	}
}

func TestWhatTheHubCannotSayDoesNotHideTheRest(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	const text = "the secret of the neighbour"
	d.hub.answers["/notes"] = `{"items":[{"id":"1","deviceId":"phone","deviceName":"phone","body":"` + text + `"}]}`
	d.hub.answers["/notifications"] = `{"items":[{"id":"1","deviceId":"phone","appId":"chat","body":"` + text + `"}]}`
	delete(d.hub.answers, "/devices")
	delete(d.hub.answers, "/files")
	messages, failed := d.reader.read(t.Context(), topics)
	if !slices.Equal(messages, []Message{{"phone", text}}) || !slices.Equal(failed, []topic{notifications, files}) {
		t.Fatalf("read %v and failed %v", messages, failed)
	}
	if logged := d.logs.String(); !strings.Contains(logged, "/devices") || strings.Contains(logged, "neighbour") {
		t.Fatalf("logged %s", logged)
	}
	d.hub.answers["/devices"], d.hub.answers["/files"] = empty, empty
	d.reads(Message{"chat", text})
}

func TestALongMessageStaysOneShortLine(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	long := strings.Repeat("ө\u0001", 20_000)
	content, err := json.Marshal(map[string]any{"items": []note{{ID: "1", DeviceName: long, Body: long + "\n"}}})
	if err != nil {
		t.Fatal(err)
	}
	d.hub.answers["/notes"] = string(content)
	messages, _ := d.reader.read(t.Context(), []topic{notes})
	line, err := json.Marshal(messages[0])
	if err != nil {
		t.Fatal(err)
	}
	if letters := utf8.RuneCountInString(messages[0].Body); letters != longestBody || len(line) > 16<<10 {
		t.Fatalf("the body has %d letters and the line %d bytes", letters, len(line))
	}
	if short := shorten("a\xffb", 10); short != "a\uFFFDb" {
		t.Fatalf("text that is not UTF-8 became %q", short)
	}
}

type shelf struct {
	page page[string]
	err  error
}

func newFeed(stored *shelf, refuse *error) *feed[string] {
	return &feed[string]{
		list: func(context.Context) (page[string], error) { return stored.page, stored.err },
		idOf: func(item string) string { return item },
		describe: func(_ context.Context, items []string) ([]Message, error) {
			return each(items, func(item string) Message { return Message{Title: item} }), *refuse
		},
	}
}

func TestAFeedKnowsWhatIsNew(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		before, after page[string]
		want          []Message
	}{
		"nothing changed":                      {page[string]{Items: []string{"b", "a"}}, page[string]{Items: []string{"b", "a"}}, nil},
		"two more":                             {page[string]{Items: []string{"b", "a"}}, page[string]{Items: []string{"d", "c", "b", "a"}}, []Message{{Title: "d"}, {Title: "c"}}},
		"the first ones":                       {page[string]{}, page[string]{Items: []string{"a"}}, []Message{{Title: "a"}}},
		"an old one moves up after a deletion": {page[string]{Items: []string{"d", "c"}, NextCursor: "more"}, page[string]{Items: []string{"e", "b"}, NextCursor: "more"}, []Message{{Title: "e"}}},
		"began early and ended late":           {page[string]{Items: []string{"d", "b"}}, page[string]{Items: []string{"d", "c", "b"}}, []Message{{Title: "c"}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var refuse error
			stored := &shelf{page: test.before}
			feed := newFeed(stored, &refuse)
			if messages, err := feed.read(t.Context()); err != nil || len(messages) != 0 {
				t.Fatalf("the first page is news: %v, %v", messages, err)
			}
			stored.page = test.after
			if messages, err := feed.read(t.Context()); err != nil || !slices.Equal(messages, test.want) {
				t.Fatalf("read() = %v, %v, want %v", messages, err, test.want)
			}
		})
	}
}

func TestWhatCouldNotBeReadOrDescribedStaysNews(t *testing.T) {
	t.Parallel()
	var refuse error
	stored := &shelf{}
	feed := newFeed(stored, &refuse)
	if _, err := feed.read(t.Context()); err != nil {
		t.Fatal(err)
	}
	stored.page.Items = []string{"a"}
	stored.err = errors.New("away")
	if _, err := feed.read(t.Context()); !errors.Is(err, stored.err) {
		t.Fatalf("read() = %v", err)
	}
	stored.err, refuse = nil, errors.New("no names")
	if _, err := feed.read(t.Context()); !errors.Is(err, refuse) {
		t.Fatalf("read() = %v", err)
	}
	refuse = nil
	if messages, err := feed.read(t.Context()); err != nil || !slices.Equal(messages, []Message{{Title: "a"}}) {
		t.Fatalf("read() = %v, %v", messages, err)
	}
}
