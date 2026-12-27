package news

import (
	"encoding/json"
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
	request := Message{Title: "An agent asks for your permission", Body: "It wants to use Bash"}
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

func (d *desktop) agents(sessions ...session) {
	d.t.Helper()
	for index := range sessions {
		one := &sessions[index]
		one.NodeID, one.Title = "phone", "Task "+one.ID
		if one.UpdatedAt.IsZero() {
			one.UpdatedAt = time.Now()
		}
	}
	items, err := json.Marshal(page[session]{Items: sessions})
	if err != nil {
		d.t.Fatal(err)
	}
	d.hub.answers["/agent-sessions"] = string(items)
}

func (d *desktop) checks(healthy map[string]bool) {
	var items []string
	for name, isHealthy := range healthy {
		items = append(items, fmt.Sprintf(`{"id":%q,"name":%q,"kind":"health_check","healthy":%t}`, name, name, isHealthy))
	}
	d.hub.answers["/jobs"] = `{"items":[` + strings.Join(items, ",") + `]}`
}

func (d *desktop) tells(want ...Message) {
	d.t.Helper()
	pieces, failed := d.reader.read(d.t.Context(), topics)
	told := each(digest(d.t.Context(), pieces), func(one told) Message { return Message{Title: one.Title, Body: one.Body} })
	if len(failed) != 0 || !slices.Equal(told, want) {
		d.t.Fatalf("told %+v and failed %v, want %+v", told, failed, want)
	}
}

func finished(id string) Message {
	return Message{Title: "Task " + id, Body: "Finished on My phone"}
}

func failed(id string) Message {
	return Message{Title: "Task " + id, Body: "Failed on My phone"}
}

func TestAComputerThatWasOffSaysWhichAgentsEnded(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "news.json")
	d := newDesktop(t)
	past := time.Now().Add(-time.Hour)
	d.agents(
		session{ID: "worked", State: "working", LastSequence: 3, UpdatedAt: past},
		session{ID: "rested", State: "idle", LastSequence: 4, UpdatedAt: past},
		session{ID: "rests", State: "idle", LastSequence: 5, UpdatedAt: past},
		session{ID: "read", State: "idle", LastSequence: 6, UpdatedAt: past},
		session{ID: "forgotten", State: "working", LastSequence: 7, UpdatedAt: past},
	)
	d.reads()
	before := d.reader.shown()[sessions]
	d.agents(
		session{ID: "worked", State: "working", LastSequence: 8},
		session{ID: "rested", State: "idle", LastSequence: 4, UpdatedAt: past},
		session{ID: "rests", State: "idle", LastSequence: 5, UpdatedAt: past},
		session{ID: "read", State: "idle", LastSequence: 6, UpdatedAt: past},
		session{ID: "forgotten", State: "working", LastSequence: 7, UpdatedAt: past},
	)
	d.reads()
	if after := d.reader.shown()[sessions]; after != before {
		t.Fatalf("each step of an agent at work writes the file: %s, then %s", before, after)
	}

	d.agents(
		session{ID: "worked", State: "idle", LastSequence: 9},
		session{ID: "rested", State: "idle", LastSequence: 9},
		session{ID: "rests", State: "idle", LastSequence: 5, UpdatedAt: past},
		session{ID: "read", State: "idle", LastSequence: 9, SeenThrough: 9},
		session{ID: "forgotten", State: "failed", LastSequence: 9, UpdatedAt: time.Now().Add(-200 * time.Hour)},
		session{ID: "began", State: "failed", LastSequence: 2},
		session{ID: "works", State: "working", LastSequence: 2},
		session{ID: "listed again", State: "idle", LastSequence: 8, UpdatedAt: past.Add(-time.Minute)},
	)
	d.restart(path)
	d.reads(failed("began"), finished("worked"), finished("rested"))
	d.reads()
	d.restart(path)
	d.reads()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(content), "Task") {
		t.Fatalf("the file holds a title: %s", content)
	}
}

func TestAnAgentThatGoesOnByItselfHasNotEnded(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "news.json")
	d := newDesktop(t)
	d.agents(session{ID: "1", State: "working", LastSequence: 3})
	d.reads()

	interrupted := session{ID: "1", State: "failed", LastSequence: 4, Continues: "restart"}
	d.agents(interrupted, session{ID: "2", State: "failed", LastSequence: 4, Continues: "restart"})
	d.reads()
	d.restart(path)
	d.reads()
	d.restart(path)
	d.agents(session{ID: "1", State: "failed", LastSequence: 5}, session{ID: "2", State: "idle", LastSequence: 9})
	d.reads(failed("1"), finished("2"))

	d.agents(session{ID: "1", State: "idle", LastSequence: 9, Continues: "limit"})
	d.reads(Message{Title: "Task 1", Body: "Waits on My phone, because the usage limit is reached. It continues by itself"})
}

func TestOnlyACheckThatTurnedIsToldAfterABreak(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "news.json")
	d := newDesktop(t)
	d.checks(map[string]bool{"Shop": true, "Mail": true})
	d.reads()
	d.checks(map[string]bool{"Shop": false, "Mail": true, "Made meanwhile": true, "Ill from the start": false})
	d.restart(path)
	d.reads(Message{Title: "Shop", Body: "Not healthy"})
}

func TestAgentsThatEndedDoNotVanishBehindNotifications(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "news.json")
	d := newDesktop(t)
	d.reads()
	var items []string
	for number := 6; number > 0; number-- {
		items = append(items, fmt.Sprintf(`{"id":%q,"deviceId":"phone","appName":"App %d"}`, idAt(time.Now().Add(time.Duration(number-60)*time.Minute)), number%3))
	}
	d.hub.answers["/notifications"] = `{"items":[` + strings.Join(items, ",") + `]}`
	others := []Message{
		{Title: "My phone: App 0", Body: "2 new messages"},
		{Title: "My phone: App 2", Body: "2 new messages"},
		{Title: "My phone: App 1", Body: "2 new messages"},
	}
	d.agents(session{ID: "1", State: "idle"}, session{ID: "2", State: "failed"})
	d.restart(path)
	d.tells(slices.Concat([]Message{failed("2"), finished("1")}, others)...)

	d = newDesktop(t)
	d.hub.answers["/agent-sessions"] = empty
	d.reads()
	d.agents(session{ID: "1", State: "idle"}, session{ID: "2", State: "idle"}, session{ID: "3", State: "idle"}, session{ID: "4", State: "failed"})
	d.restart(path)
	d.tells(Message{Title: "Your agents", Body: "Task 4: Failed on My phone · Task 1: Finished on My phone · Task 2: Finished on My phone · Task 3: Finished on My phone"})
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
