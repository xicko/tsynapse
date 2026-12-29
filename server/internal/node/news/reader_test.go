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
	"time"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/node"
)

const (
	me    = `{"deviceId":"desk"}`
	empty = `{"items":[]}`
)

type fakeHub struct {
	answers map[string]string
	asked   []string
	unknown []string
}

func (h *fakeHub) Read(_ context.Context, path string, query url.Values, result any) error {
	h.asked = append(h.asked, path+"?"+query.Encode())
	if slices.Contains(h.unknown, path) {
		return node.ErrUnknownPath
	}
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
	counts []int
}

func newDesktop(t *testing.T) *desktop {
	t.Helper()
	d := &desktop{t: t, hub: &fakeHub{unknown: []string{"/file-entries"}, answers: map[string]string{
		"/me":                 me,
		"/withdrawn-messages": empty,
		"/announcements":      empty,
		"/devices":            `{"items":[{"id":"phone","displayName":"My phone"}]}`,
		"/notifications":      empty,
		"/notes":              empty,
		"/files":              empty,
		"/file-arrivals":      empty,
		"/jobs":               empty,
		"/agent-approvals":    empty,
		"/agent-sessions":     empty,
	}}}
	count := func(requests int) { d.counts = append(d.counts, requests) }
	d.reader = newReader(d.hub, slog.New(slog.NewTextHandler(&d.logs, nil)), count)
	return d
}

func (d *desktop) reads(want ...Message) {
	d.t.Helper()
	messages, failed := d.reader.read(d.t.Context(), topics)
	if len(failed) != 0 || !slices.Equal(texts(messages), want) {
		d.t.Fatalf("read %v and failed %v, want %v", messages, failed, want)
	}
}

func texts(pieces []piece) []Message {
	return each(pieces, func(one piece) Message { return Message{Title: one.Title, Body: one.Body} })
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
	d.reads(Message{Title: "My phone", Body: "Buy milk"}, Message{Title: "New file", Body: "photo.jpg"})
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
	d.reads(Message{Title: "New file", Body: "for this one.txt"}, Message{Title: "New file", Body: "for everyone.txt"})
}

func TestAGroupIsShownOnceWhenItIsThere(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.hub.answers["/file-entries"], d.hub.unknown = empty, nil
	d.reads()
	group := `{"group":{"id":"1","deviceId":"phone","name":"Trip","count":40,"arrived":%d,"arrivedAt":"%s"}}`
	now := time.Now().UTC().Format(time.RFC3339)
	d.hub.answers["/file-entries"] = `{"items":[{"file":{"id":"2","deviceId":"phone","name":"photo.jpg"}},` + fmt.Sprintf(group, 39, now) + `]}`
	d.reads(Message{Title: "New file", Body: "photo.jpg"})
	d.hub.answers["/file-entries"] = `{"items":[` + fmt.Sprintf(group, 40, now) + `]}`
	d.reads(Message{Title: "40 new files", Body: "Trip"})
	d.reads()

	missing := strings.Replace(group, `"id":"1"`, `"id":"3"`, 1)
	d.hub.answers["/file-entries"] = `{"items":[` + fmt.Sprintf(missing, 38, "2026-01-01T00:00:00Z") + `]}`
	d.reads(Message{Title: "38 of 40 files", Body: "Trip"})
	d.reads()
	d.hub.answers["/file-entries"] = `{"items":[` + fmt.Sprintf(missing, 40, now) + `]}`
	d.reads(Message{Title: "40 new files", Body: "Trip"})
}

func TestAGroupThatCameStraightIsShownOnce(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	arrived := `{"id":"%d","senderId":"phone","recipientId":"desk","name":"%d.jpg","way":"direct","group":{"key":"trip-0001","name":"Trip","count":3,"arrived":%d}}`
	d.hub.answers["/file-arrivals"] = `{"items":[` + fmt.Sprintf(arrived, 1, 1, 1) + `]}`
	d.reads()
	d.hub.answers["/file-arrivals"] = `{"items":[` + fmt.Sprintf(arrived, 3, 3, 3) + "," + fmt.Sprintf(arrived, 2, 2, 3) + "," + fmt.Sprintf(arrived, 1, 1, 3) + `]}`
	d.reads(Message{Title: "Trip from My phone", Body: "3 files are on this computer now"})
	d.reads()
}

func TestAFileThatTheNodeTakesIsLeftToTheNode(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reader.nodeTellsFiles = func() bool { return true }
	d.reads()
	d.hub.answers["/files"] = `{"items":[
		{"id":"2","deviceId":"phone","recipientId":"desk","name":"for this one.txt"},
		{"id":"1","deviceId":"phone","name":"for everyone.txt"}]}`
	d.hub.answers["/file-arrivals"] = `{"items":[{"id":"1","senderId":"phone","recipientId":"desk","name":"straight.txt","way":"direct"}]}`
	d.reads(Message{Title: "New file", Body: "for everyone.txt"})
}

func TestAFileThatCameStraightToAnotherNodeIsShown(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	d.hub.answers["/file-arrivals"] = `{"items":[
		{"id":"4","senderId":"gone","recipientId":"desk","name":"plan.txt","way":"direct"},
		{"id":"3","senderId":"phone","recipientId":"desk","name":"contract.pdf","way":"direct"},
		{"id":"2","senderId":"phone","recipientId":"desk","name":"through the hub.txt","way":"hub"},
		{"id":"1","senderId":"phone","recipientId":"laptop","name":"elsewhere.txt","way":"direct"}]}`
	d.reads(Message{Title: "plan.txt", Body: "It is on this computer now"}, Message{Title: "contract.pdf from My phone", Body: "It is on this computer now"})
	d.reads()
}

func TestAHubWithoutAHistoryIsNoProblem(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	delete(d.hub.answers, "/file-arrivals")
	d.hub.unknown = append(d.hub.unknown, "/file-arrivals")
	d.reads()
	if d.logs.Len() != 0 {
		t.Fatalf("it logged %s", d.logs.String())
	}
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
	d.reads(Message{Title: "com.example.mail", Body: "Only a body"}, Message{Title: "My phone: Chat", Body: "Kim · Hello"})
}

func TestWhatMadeNoSoundOnItsPhoneIsNotShown(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	d.hub.answers["/notifications"] = `{"items":[
		{"id":"2","deviceId":"phone","appId":"com.example.weather","title":"Rain","silent":true},
		{"id":"1","deviceId":"phone","appId":"com.example.chat","appName":"Chat","title":"Kim","body":"Hello"}]}`
	d.reads(Message{Title: "My phone: Chat", Body: "Kim · Hello"})
	d.reads()
}

func TestACodeIsTheTitleAndCanBeCopied(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	posted := func(ago time.Duration) string { return time.Now().Add(-ago).Format(time.RFC3339) }
	d.hub.answers["/notifications"] = `{"items":[
		{"id":"3","deviceId":"phone","appId":"sms","appName":"Messages","title":"Sample Bank","body":"Your code is 482913","code":"482913","chatId":"1","postedAt":"` + posted(time.Minute) + `"},
		{"id":"2","deviceId":"phone","appId":"sms","appName":"Messages","title":"Sample Shop","body":"Your code is 7291","code":"7291","postedAt":"` + posted(time.Hour) + `"},
		{"id":"1","deviceId":"phone","appId":"sms","appName":"Messages","title":"Sample Post","body":"Your code is 6127","code":"6127","silent":true,"postedAt":"` + posted(time.Hour) + `"}]}`
	pieces, failed := d.reader.read(t.Context(), topics)
	if len(failed) > 0 || len(pieces) != 2 {
		t.Fatalf("read %+v, failed %v", pieces, failed)
	}
	code, old := pieces[0], pieces[1]
	if code.Code == nil || code.Code.Text != "482913" || code.Code.SecondsLeft < 500 || code.Code.SecondsLeft > 541 || !code.urgent || code.chat != nil {
		t.Errorf("the code is %+v", code)
	}
	if code.Title != "482 913 · Sample Bank" || code.Body != "Your code is 482913 · My phone: Messages" {
		t.Errorf("the code is shown as %q, %q", code.Title, code.Body)
	}
	if old.Code != nil || old.Title != "My phone: Messages" {
		t.Errorf("an old code is shown as %+v", old)
	}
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
	d.reads(Message{Title: "Water the plants", Body: "The ones in the kitchen"})
	d.reads()
	run("day_count", "run-3", "succeeded", finished)
	d.reads(Message{Title: "Water the plants", Body: "12 days left"})
	run("day_count", "run-4", "failed", finished)
	d.reads()
	run("health_check", "run-5", "succeeded", finished)
	d.reads()
}

func TestAQuestionAndAPlanAreAnnouncedWithoutWhatTheySay(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	d.hub.answers["/agent-approvals"] = `{"items":[` +
		`{"id":"1","tool":"question","kind":"question","summary":"secret","questions":[{"text":"secret","choices":[],"multiple":false}]},` +
		`{"id":"2","tool":"plan","kind":"plan","summary":"# secret"}]}`
	d.reads(
		Message{Title: "An agent asks for your permission", Body: "It asks you something"},
		Message{Title: "An agent asks for your permission", Body: "It has a plan for you to read"},
	)
}

func TestAnApprovalNamesTheToolAndNotWhatTheAgentWantsToRun(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	d.hub.answers["/agent-approvals"] = `{"items":[{"id":"1","tool":"Bash","summary":"curl https://example.com/?key=secret"}]}`
	d.reads(Message{Title: "An agent asks for your permission", Body: "It wants to use Bash"})
	if !slices.Contains(d.hub.asked, "/agent-approvals?limit=100&status=pending") {
		t.Fatalf("asked for %v, want only the pending ones", d.hub.asked)
	}
}

func TestAnApprovalNamesTheComputerWhenItIsKnown(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.hub.answers["/agent-sessions"] = `{"items":[{"id":"s1","nodeId":"phone","title":"Fix the tests","state":"waiting"}]}`
	d.reads()
	d.hub.answers["/agent-approvals"] = `{"items":[{"id":"1","sessionId":"s1","tool":"Bash"},{"id":"2","sessionId":"s2","tool":"Write"}]}`
	d.reads(
		Message{Title: "Fix the tests", Body: "My phone waits for your answer: Bash"},
		Message{Title: "An agent asks for your permission", Body: "It wants to use Write"},
	)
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
	if !slices.Equal(texts(messages), []Message{{Title: "phone", Body: text}}) || !slices.Equal(failed, []topic{notifications, files}) {
		t.Fatalf("read %v and failed %v", messages, failed)
	}
	if logged := d.logs.String(); !strings.Contains(logged, "/devices") || strings.Contains(logged, "neighbour") {
		t.Fatalf("logged %s", logged)
	}
	d.hub.answers["/devices"], d.hub.answers["/files"] = empty, empty
	d.reads(Message{Title: "chat", Body: text})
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
	line, err := json.Marshal(messages[0].Message)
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
		describe: func(_ context.Context, items []string) ([]piece, error) {
			return each(items, func(item string) piece { return piece{Message: Message{Title: item}} }), *refuse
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
			if messages, err := feed.read(t.Context()); err != nil || !slices.Equal(texts(messages), test.want) {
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
	if messages, err := feed.read(t.Context()); err != nil || !slices.Equal(texts(messages), []Message{{Title: "a"}}) {
		t.Fatalf("read() = %v, %v", messages, err)
	}
}

func TestAHealthChangeIsShownOnceAsOnAPhone(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	check := func(run, healthy, message string) {
		d.hub.answers["/jobs"] = fmt.Sprintf(`{"items":[{"id":"1","name":"Shop","kind":"health_check"%s,
			"lastRun":{"id":%q,"status":"succeeded","message":%q,"finishedAt":"2026-01-02T03:04:05Z"}}]}`, healthy, run, message)
	}
	d.reads()
	check("run-1", "", "")
	d.reads()
	check("run-2", `,"healthy":true`, "answered 200 OK")
	d.reads()
	check("run-3", `,"healthy":false`, "answered 503")
	d.reads(Message{Title: "Shop", Body: "Not healthy: answered 503"})
	check("run-4", `,"healthy":false`, "answered 503")
	d.reads()
	check("run-5", `,"healthy":true`, "answered 200 OK")
	d.reads(Message{Title: "Shop", Body: "Healthy again: answered 200 OK"})
}

func TestTheEndOfAnAgentSessionIsShown(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	in := func(state string) {
		d.hub.answers["/agent-sessions"] = fmt.Sprintf(`{"items":[{"id":"1","nodeId":"phone","title":"Fix the tests","prompt":"secret","state":%q}]}`, state)
	}
	in("idle")
	d.reads()
	in("working")
	d.reads()
	in("idle")
	d.reads(Message{Title: "Fix the tests", Body: "Finished on My phone"})
	d.reads()
	in("working")
	d.reads()
	in("stopped")
	d.reads()
	in("working")
	d.reads()
	d.hub.answers["/agent-sessions"] = `{"items":[{"id":"1","nodeId":"phone","title":"Fix the tests","state":"idle","unanswered":"Bash"}]}`
	d.reads(Message{Title: "Fix the tests", Body: "Stopped on My phone, because nobody answered: Bash"})
	in("failed")
	delete(d.hub.answers, "/devices")
	d.reader.names.receive(events.DevicesSynced)
	if pieces, failed := d.reader.read(t.Context(), topics); len(pieces) != 0 || !slices.Equal(failed, []topic{sessions}) {
		t.Fatalf("read %v and failed %v", pieces, failed)
	}
	d.hub.answers["/devices"] = empty
	d.reads(Message{Title: "Fix the tests", Body: "Failed"})
}

func TestFilesOfOneDeviceAreJoinedUnderItsName(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	var items []string
	for number := 12; number > 0; number-- {
		items = append(items, fmt.Sprintf(`{"id":"%02d","deviceId":"phone","name":"%d.jpg"}`, number, number))
	}
	d.hub.answers["/files"] = `{"items":[` + strings.Join(items, ",") + `]}`
	pieces, _ := d.reader.read(t.Context(), topics)
	if got := shown(digest(t.Context(), pieces)); !slices.Equal(got, []Message{{Name: "with file:12", Title: "My phone", Body: "12 new files", About: About{Category: "files"}}}) {
		t.Fatalf("shown %v", got)
	}
}

func TestHowManyRequestsWaitIsToldAlsoWhenTheyAreNotNew(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.hub.answers["/agent-approvals"] = `{"items":[{"id":"2","tool":"Edit"},{"id":"1","tool":"Bash"}]}`
	d.reader.read(t.Context(), []topic{approvals})
	d.hub.answers["/agent-approvals"] = `{"items":[{"id":"2","tool":"Edit"}]}`
	d.reader.read(t.Context(), []topic{approvals})
	delete(d.hub.answers, "/agent-approvals")
	d.reader.read(t.Context(), []topic{approvals})
	d.hub.answers["/agent-approvals"] = empty
	d.reader.read(t.Context(), []topic{approvals, notes})
	if want := []int{2, 1, 0}; !slices.Equal(d.counts, want) {
		t.Fatalf("told %v, want %v", d.counts, want)
	}
}
