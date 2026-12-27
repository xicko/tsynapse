package news

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func idAt(moment time.Time) string {
	return idsFrom(moment) + "-7000-8000-000000000000"
}

func (d *desktop) restart(path string) {
	d.t.Helper()
	before, err := openMemory(path)
	if err != nil {
		d.t.Fatal(err)
	}
	if err := before.save(d.reader.shown()); err != nil {
		d.t.Fatal(err)
	}
	after, err := openMemory(path)
	if err != nil {
		d.t.Fatal(err)
	}
	d.reader = newReader(d.hub, slog.New(slog.NewTextHandler(&d.logs, nil)), func(int) {})
	d.reader.goOnAfter(after.saved, time.Now())
}

func (d *desktop) notes(notes ...string) {
	var items []string
	for _, note := range slices.Backward(notes) {
		id, body, _ := strings.Cut(note, " ")
		items = append(items, fmt.Sprintf(`{"id":%q,"deviceId":"phone","deviceName":"phone","body":%q}`, id, body))
	}
	d.hub.answers["/notes"] = `{"items":[` + strings.Join(items, ",") + `]}`
}

func TestAComputerThatWasOffShowsWhatItMissed(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "tsynapse", "news.json")
	d := newDesktop(t)
	now := time.Now()
	seen := idAt(now.Add(-10*24*time.Hour)) + " Seen"
	d.notes(seen)
	d.reads()
	d.hub.answers["/agent-approvals"] = `{"items":[{"id":"1","tool":"Bash"}]}`
	request := Message{Title: "An agent needs your approval", Body: "It wants to use Bash"}
	d.reads(request)
	d.reads()

	tooOld, missed := idAt(now.Add(-8*24*time.Hour))+" Too old", idAt(now.Add(-2*24*time.Hour))+" Missed"
	oldRun, newRun := idAt(now.Add(-13*time.Hour)), idAt(now.Add(-time.Hour))
	d.notes(seen, tooOld, missed)
	d.hub.answers["/jobs"] = fmt.Sprintf(`{"items":[
		{"id":"1","name":"Old","kind":"reminder","parameters":{"message":"Yesterday"},"lastRun":{"id":%q,"status":"succeeded","finishedAt":"2026-01-02T03:04:05Z"}},
		{"id":"2","name":"New","kind":"reminder","parameters":{"message":"This morning"},"lastRun":{"id":%q,"status":"succeeded","finishedAt":"2026-01-02T03:04:05Z"}}]}`, oldRun, newRun)
	d.restart(path)
	d.reads(request, Message{Title: "My phone", Body: "Missed"}, Message{Title: "New", Body: "This morning"})
	d.reads()
	d.restart(path)
	d.reads(request)

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(content), "Missed") || strings.Contains(string(content), "Bash") {
		t.Fatalf("the file holds more than ids: %s", content)
	}
}

func (d *desktop) agents(sessions ...string) {
	var items []string
	for _, session := range sessions {
		id, state, _ := strings.Cut(session, " ")
		state, ago, _ := strings.Cut(state, " ")
		away, _ := time.ParseDuration(ago)
		items = append(items, fmt.Sprintf(`{"id":%q,"nodeId":"phone","title":"Task %s","state":%q,"updatedAt":%q}`, id, id, state, time.Now().Add(-away).Format(time.RFC3339)))
	}
	d.hub.answers["/agent-sessions"] = `{"items":[` + strings.Join(items, ",") + `]}`
}

func (d *desktop) check(healthy bool) {
	d.hub.answers["/jobs"] = fmt.Sprintf(`{"items":[{"id":"shop","name":"Shop","kind":"health_check","healthy":%t}]}`, healthy)
}

func TestAComputerThatWasOffSaysWhichAgentsEnded(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "news.json")
	d := newDesktop(t)
	d.agents("2 running", "3 idle", "4 running")
	d.check(true)
	d.reads()

	d.agents("1 idle", "2 idle", "3 idle", "4 failed 200h", "5 failed", "6 running")
	d.check(false)
	d.restart(path)
	d.reads(
		Message{Title: "Shop", Body: "Not healthy"},
		Message{Title: "Task 2", Body: "Finished on My phone"},
		Message{Title: "Task 5", Body: "Failed on My phone"},
	)
	d.reads()
	d.restart(path)
	d.reads()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(content), "Task") || strings.Contains(string(content), "Shop") {
		t.Fatalf("the file holds more than ids and states: %s", content)
	}
}

func TestManyAgentsThatEndedMeanwhileAreOneMessage(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "news.json")
	d := newDesktop(t)
	d.agents("1 running")
	d.reads()
	d.agents("1 idle", "2 idle", "3 idle", "4 failed")
	d.restart(path)
	pieces, _ := d.reader.read(t.Context(), topics)
	if messages := digest(pieces); len(messages) != 1 || messages[0].Title != "Your agents" || messages[0].Body != "4 new messages" {
		t.Fatalf("told %+v", messages)
	}
}

func TestTheFirstStartShowsNothing(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.notes(idAt(time.Now()) + " From before")
	d.hub.answers["/agent-approvals"] = `{"items":[{"id":"1","tool":"Bash"}]}`
	d.reader.goOnAfter(nil, time.Now())
	d.reads()
}

func TestABrokenMemoryIsLikeAFirstStart(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "news.json")
	if err := os.WriteFile(path, []byte(`{"notes":`), 0o600); err != nil {
		t.Fatal(err)
	}
	opened, err := openMemory(path)
	if err == nil || opened.saved != nil {
		t.Fatalf("a broken file is read as %v, %v", opened.saved, err)
	}
	if err := opened.save(map[topic]string{notes: "1"}); err != nil {
		t.Fatal(err)
	}
	if opened, err = openMemory(path); err != nil || opened.saved[notes] != "1" {
		t.Fatalf("read %v, %v", opened.saved, err)
	}
}

func TestMoreThanAPageIsNotCounted(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	var items []string
	for number := 9; number > 0; number-- {
		items = append(items, fmt.Sprintf(`{"id":"%d","deviceId":"phone","appId":"chat"}`, number))
	}
	d.hub.answers["/notifications"] = `{"items":[` + strings.Join(items, ",") + `],"nextCursor":"more"}`
	d.reads(Message{Title: "tsynapse", Body: "More than 9 new messages from your devices"})
}
