package news

import (
	"encoding/json"
	"slices"
	"testing"
	"time"
)

func TestAMessageSaysWhatItIsAbout(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.hub.answers["/jobs"] = `{"items":[{"id":"shop","name":"Shop","kind":"http_check","healthy":true}]}`
	d.hub.answers["/agent-sessions"] = `{"items":[{"id":"s1","nodeId":"phone","title":"Fix the tests","state":"running"}]}`
	d.reads()
	d.hub.answers["/notifications"] = `{"items":[{"id":"n1","deviceId":"phone","appId":"chat","title":"Kim","body":"Hello"}]}`
	d.hub.answers["/notes"] = `{"items":[{"id":"n2","deviceId":"phone","deviceName":"phone","body":"Buy milk"}]}`
	d.hub.answers["/files"] = `{"items":[{"id":"f1","deviceId":"phone","name":"photo.jpg"}]}`
	d.hub.answers["/file-arrivals"] = `{"items":[{"id":"a1","senderId":"phone","recipientId":"desk","name":"plan.txt","way":"direct"}]}`
	d.hub.answers["/jobs"] = `{"items":[{"id":"shop","name":"Shop","kind":"http_check","healthy":false}]}`
	d.hub.answers["/agent-sessions"] = `{"items":[{"id":"s1","nodeId":"phone","title":"Fix the tests","state":"idle"}]}`
	d.hub.answers["/agent-approvals"] = `{"items":[{"id":"q1","sessionId":"s1","tool":"Bash"}]}`
	pieces, failed := d.reader.read(t.Context(), topics)
	if len(failed) != 0 {
		t.Fatalf("not read: %v", failed)
	}
	var got []About
	for _, one := range pieces {
		got = append(got, one.About)
	}
	for _, want := range []About{
		{Category: "notification", NotificationID: "n1"},
		{Category: "note", NoteID: "n2"},
		{Category: "files", FileID: "f1"},
		{Category: "received"},
		{Category: "jobs", JobID: "shop"},
		{Category: "agents", SessionID: "s1"},
		{Category: "agents", SessionID: "s1", ApprovalID: "q1"},
	} {
		if !slices.Contains(got, want) {
			t.Errorf("no message is about %+v, only %+v", want, got)
		}
	}
}

func TestAFolderOpensItselfAndNoFile(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.hub.answers["/file-entries"], d.hub.unknown = empty, nil
	d.reads()
	now := time.Now().UTC().Format(time.RFC3339)
	d.hub.answers["/file-entries"] = `{"items":[{"group":{"id":"g1","deviceId":"phone","name":"Trip","count":40,"arrived":40,"arrivedAt":"` + now + `"}}]}`
	pieces, failed := d.reader.read(t.Context(), topics)
	if len(failed) != 0 || len(pieces) != 1 || pieces[0].About != (About{Category: "files", GroupID: "g1"}) {
		t.Fatalf("the folder is told as %+v, not read: %v", pieces, failed)
	}
}

func TestACountOpensThePageOnlyWhenAllAreFromIt(t *testing.T) {
	t.Parallel()
	of := func(category, source string, count int) []piece {
		pieces := chats(source, count)
		for at := range pieces {
			pieces[at].About = About{Category: category, FileID: "one"}
		}
		return pieces
	}
	if got := digest(t.Context(), of("files", "phone", 5)); len(got) != 1 || got[0].About != (About{Category: "files"}) {
		t.Errorf("five files are about %+v", got)
	}
	mixed := slices.Concat(of("files", "a", 9), of("files", "b", 8), of("files", "c", 1), of("notification", "d", 1))
	if got := digest(t.Context(), mixed); got[len(got)-1].About != (About{}) {
		t.Errorf("files and notifications together are about %+v", got)
	}
}

func TestAMessageAboutNothingSaysNothing(t *testing.T) {
	t.Parallel()
	line, err := json.Marshal(Message{Title: "tsynapse", Body: "text"})
	if want := `{"title":"tsynapse","body":"text"}`; err != nil || string(line) != want {
		t.Fatalf("written %s (%v), want %s", line, err, want)
	}
}
