package agents

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/fileanswer"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func pictureOf(t *testing.T, width, height int) []byte {
	t.Helper()
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewGray(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

func (b *bench) upload(name string, content []byte) AgentAttachment {
	b.t.Helper()
	response := b.phone.Post("/agent-attachments?name="+name, "Content-Type: "+binaryType, bytes.NewReader(content))
	if response.Code != http.StatusCreated {
		b.t.Fatalf("status = %d: %s", response.Code, response.Body)
	}
	return coretest.Decode[AgentAttachment](b.t, response.Body.Bytes())
}

func (b *bench) wantStored(id string, want bool) {
	b.t.Helper()
	_, err := os.Stat(b.fixture.Contents.Directory + "/" + id)
	if err != nil && !os.IsNotExist(err) {
		b.t.Fatal(err)
	}
	status := http.StatusNotFound
	if want {
		status = http.StatusOK
	}
	if answered := b.laptop.Get("/agent-attachments/" + id + "/content").Code; answered != status || (err == nil) != want {
		b.t.Fatalf("the attachment is on disk: %v, status = %d, want it to be there: %v", err == nil, answered, want)
	}
}

func (b *bench) sayWith(id, key, text string, status int, attachments ...string) string {
	b.t.Helper()
	response := b.phone.Post("/agent-sessions/"+id+"/messages", keyed(key), map[string]any{"text": text, "attachments": attachments})
	coretest.WantStatus(b.t, response.Code, status)
	return response.Body.String()
}

func (b *bench) startWith(prompt string, attachments ...string) AgentSession {
	b.t.Helper()
	response := b.phone.Post("/agent-sessions", map[string]any{"prompt": prompt, "targets": []map[string]any{target(workshop)}, "attachments": attachments})
	coretest.WantStatus(b.t, response.Code, http.StatusCreated)
	return coretest.Decode[AgentSessionList](b.t, response.Body.Bytes()).Items[0]
}

func prompted(number int64, text string, attachments ...string) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: 1, Kind: "prompt", Text: text, Attachments: attachments}
}

func idsOf(attachments []AgentAttachment) []string {
	var ids []string
	for _, attachment := range attachments {
		ids = append(ids, attachment.ID)
	}
	return ids
}

func TestTheTypeOfAnAttachmentComesFromItsBytes(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	small := image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.Black, color.White})
	var moving, photo bytes.Buffer
	if err := gif.Encode(&moving, small, nil); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&photo, small, nil); err != nil {
		t.Fatal(err)
	}
	webp := []byte("RIFF\x1a\x00\x00\x00WEBPVP8L\x0d\x00\x00\x00\x2f\x00\x00\x00\x10\x07\x10\x11\x11\x88\x88\xfe\x07\x00")
	for _, test := range []struct {
		name    string
		content []byte
		want    string
	}{
		{"shot.png", pictureOf(t, 3, 2), "image/png"},
		{"notes.txt", pictureOf(t, 3, 2), "image/png"},
		{"photo.jpg", photo.Bytes(), "image/jpeg"},
		{"moving.gif", moving.Bytes(), "image/gif"},
		{"small.webp", webp, "image/webp"},
		{"shot.png", []byte("<!DOCTYPE html><script>alert(1)</script>"), plainType},
		{"shot.png", []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`), plainType},
		{"shot.png", []byte("\x89PNG\r\n\x1a\n<script>alert(1)</script>"), binaryType},
		{"huge.png", pictureOf(t, longestSide+1, 1), binaryType},
		{"report.pdf", []byte("%PDF-1.7\n"), portableType},
		{"program", []byte("\x7fELF\x02\x01\x01\x00"), binaryType},
	} {
		uploaded := b.upload(test.name, test.content)
		if uploaded.MediaType != test.want || uploaded.Name != test.name || uploaded.SizeBytes != int64(len(test.content)) {
			t.Errorf("%s is %+v, want %s", test.name, uploaded, test.want)
		}
	}
}

func TestOnlyPicturesAreShownInAPage(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	content := func(attachment AgentAttachment) (http.Header, []byte) {
		response := b.laptop.Get("/agent-attachments/" + attachment.ID + "/content")
		coretest.WantStatus(t, response.Code, http.StatusOK)
		return response.Header(), response.Body.Bytes()
	}
	picture, page := pictureOf(t, 3, 2), []byte("<html><script>alert(1)</script></html>")
	shown, shownContent := content(b.upload("shot.png", picture))
	saved, savedContent := content(b.upload("page.html", page))
	if !bytes.Equal(shownContent, picture) || !bytes.Equal(savedContent, page) {
		t.Fatal("the content changed on its way")
	}
	if shown.Get("Content-Type") != "image/png" || !strings.HasPrefix(shown.Get("Content-Disposition"), "inline") {
		t.Fatalf("a picture comes as %v", shown)
	}
	if saved.Get("Content-Type") != binaryType || !strings.HasPrefix(saved.Get("Content-Disposition"), "attachment") {
		t.Fatalf("a page comes as %v", saved)
	}
	for _, header := range []http.Header{shown, saved} {
		if header.Get("X-Content-Type-Options") != "nosniff" || header.Get("Content-Security-Policy") != fileanswer.RunsNothing || !strings.HasPrefix(header.Get("Cache-Control"), "private") {
			t.Fatalf("the headers are %v", header)
		}
	}
	coretest.WantStatus(t, b.phone.Get("/agent-attachments/"+uuid.NewString()+"/content").Code, http.StatusNotFound)
}

func TestAnAttachmentIsSentAsBytesAndHasAName(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	picture := pictureOf(t, 1, 1)
	coretest.WantStatus(t, b.phone.Post("/agent-attachments?name=a.png", "Content-Type: image/png", bytes.NewReader(picture)).Code, http.StatusUnsupportedMediaType)
	coretest.WantStatus(t, b.phone.Post("/agent-attachments", "Content-Type: "+binaryType, bytes.NewReader(picture)).Code, http.StatusUnprocessableEntity)
	padded := slices.Concat(picture, make([]byte, pictureLimit))
	coretest.WantStatus(t, b.phone.Post("/agent-attachments?name=a.png", "Content-Type: "+binaryType, bytes.NewReader(padded)).Code, http.StatusRequestEntityTooLarge)
	if left, err := os.ReadDir(b.fixture.Contents.Directory); err != nil || len(left) != 0 {
		t.Fatalf("%d refused attachments stay, %v", len(left), err)
	}
}

func TestAPromptTakesItsPicturesAlong(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	picture := pictureOf(t, 3, 2)
	shot, notes := b.upload("shot.png", picture), b.upload("notes.txt", []byte("look at this"))
	session := b.startWith("", shot.ID, notes.ID)
	digest := sha256.Sum256(picture)
	want := nodelink.AgentAttachment{ID: shot.ID, Name: "shot.png", MediaType: "image/png", SizeBytes: int64(len(picture)), SHA256: hex.EncodeToString(digest[:])}
	if started := b.node.started[0]; len(started.Attachments) != 2 || started.Attachments[0] != want || started.Attachments[1].ID != notes.ID || started.Prompt != "" {
		t.Fatalf("the computer was told %+v", started)
	}
	b.deliver(session.ID, prompted(1, "", shot.ID, notes.ID, uuid.NewString(), "no id"), state(2, 1, stateIdle))
	if events := b.events(session.ID); !slices.Equal(events[len(events)-2].Attachments, []AgentAttachment{shot, notes}) {
		t.Fatalf("the events are %+v", events)
	}
	if shown := b.session(session.ID); !slices.Equal(shown.Attachments, []AgentAttachment{shot, notes}) {
		t.Fatalf("the session shows %+v", shown.Attachments)
	}
	coretest.WantStatus(t, b.phone.Post("/agent-sessions", map[string]any{"prompt": " ", "targets": []map[string]any{target(workshop)}}).Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+session.ID+"/messages", map[string]any{"text": " "}).Code, http.StatusUnprocessableEntity)
}

func TestAnAttachmentOfAnotherSessionIsNotShown(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	shot := b.upload("shot.png", pictureOf(t, 1, 1))
	b.startWith("look", shot.ID)
	other := b.startOne().ID
	b.deliver(other, prompted(1, "look", shot.ID))
	if events := b.events(other); len(events[len(events)-1].Attachments) != 0 {
		t.Fatalf("a computer named the attachment of another session: %+v", events)
	}
}

func TestTheSameStartWithOtherPicturesIsAnotherRequest(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	first, second := b.upload("a.png", pictureOf(t, 1, 1)), b.upload("b.png", pictureOf(t, 2, 1))
	start := func(attachments ...string) int {
		return b.phone.Post("/agent-sessions", keyed("start-0001"), map[string]any{"prompt": "look", "targets": []map[string]any{target(workshop)}, "attachments": attachments}).Code
	}
	coretest.WantStatus(t, start(first.ID), http.StatusCreated)
	coretest.WantStatus(t, start(first.ID), http.StatusCreated)
	coretest.WantStatus(t, start(second.ID), http.StatusConflict)
	coretest.WantStatus(t, start(), http.StatusConflict)
	if len(b.node.started) != 1 {
		t.Fatalf("%d agents started, want 1", len(b.node.started))
	}
}

func TestTheSameMessageWithAPictureArrivesOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	id := b.idle()
	first, second := b.upload("a.png", pictureOf(t, 1, 1)), b.upload("b.png", pictureOf(t, 2, 1))
	b.sayWith(id, "message-1", "look", http.StatusAccepted, first.ID)
	b.sayWith(id, "message-1", "look", http.StatusAccepted, first.ID)
	b.sayWith(id, "message-1", "look", http.StatusConflict, second.ID)
	b.sayWith(id, "message-1", "look", http.StatusConflict)
	b.wantSent("look")
	if sent := b.node.sent[0]; len(sent.Attachments) != 1 || sent.Attachments[0].ID != first.ID || sent.MessageID == "" {
		t.Fatalf("the computer was told %+v", sent)
	}
}

func TestAMessageWithAPictureWaitsForTheComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	b.linked()
	shot := b.upload("shot.png", pictureOf(t, 1, 1))
	if answer := b.sayWith(id, "message-1", "", http.StatusAccepted, shot.ID); !strings.Contains(answer, `"queued":true`) {
		t.Fatalf("the message does not wait: %s", answer)
	}
	if waiting := b.waiting(id); len(waiting) != 1 || !slices.Equal(waiting[0].Attachments, []AgentAttachment{shot}) {
		t.Fatalf("%+v waits", waiting)
	}
	b.clock.advance(messageKeptFor - time.Minute)
	b.forget()
	if err := b.service.forgetUnused(t.Context()); err != nil {
		t.Fatal(err)
	}
	b.comeBack(id)
	b.wantWaiting(id)
	if len(b.node.sent) != 1 || len(b.node.sent[0].Attachments) != 1 || b.node.sent[0].Attachments[0].ID != shot.ID {
		t.Fatalf("the computer got %+v", b.node.sent)
	}
}

func TestAnOlderComputerRefusesPicturesAndTakesText(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.node.older = true
	b.fixture.Nodes.Handlers = map[string]coretest.NodeHandler{}
	for _, method := range []string{nodelink.MethodAgentStartAttached, nodelink.MethodAgentSendAttached, nodelink.MethodAgentForget} {
		b.fixture.Nodes.Handlers[method] = func(string, any) (any, error) {
			return nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "%s is not supported here", method)
		}
	}
	maps.Copy(b.fixture.Nodes.Handlers, b.node.handlers())
	b.linked(workshop)
	id := b.idle()
	shot := b.upload("shot.png", pictureOf(t, 1, 1))
	if failed := b.startWith("look", shot.ID); failed.State != stateFailed || failed.Failure != errOlderNode.Error() {
		t.Fatalf("the session is %s: %s", failed.State, failed.Failure)
	}
	if answer := b.sayWith(id, "message-1", "look", http.StatusConflict, shot.ID); !strings.Contains(answer, "Update it") {
		t.Fatalf("the answer is %s", answer)
	}
	b.wantSent()
	b.wantWaiting(id)
	b.linked()
	b.sayWith(id, "message-2", "look", http.StatusAccepted, shot.ID)
	b.say(b.phone, id, "message-3", "only text", http.StatusAccepted)
	b.comeBack(id)
	b.wantSent("only text")
	events := b.events(id)
	refused := events[slices.IndexFunc(events, func(event AgentEvent) bool { return event.Kind == kindError })]
	if refused.Text != "Not delivered, because "+errOlderNode.Error()+":\nlook" || !slices.Equal(idsOf(refused.Attachments), []string{shot.ID}) {
		t.Fatalf("the owner reads %+v", refused)
	}
}

func TestAMessageNeverGoesWithoutItsPicture(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	id := b.idle()
	if answer := b.sayWith(id, "message-1", "look", http.StatusUnprocessableEntity, uuid.NewString()); !strings.Contains(answer, attachmentGone) {
		t.Fatalf("the answer is %s", answer)
	}
	response := b.phone.Post("/agent-sessions", map[string]any{"prompt": "look", "targets": []map[string]any{target(workshop)}, "attachments": []string{uuid.NewString()}})
	coretest.WantStatus(t, response.Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "look", "attachments": []string{uuid.NewString()}}).Code, http.StatusUnprocessableEntity)
	b.wantSent()
	if len(b.node.started) != 1 {
		t.Fatalf("an agent started without its picture: %+v", b.node.started)
	}

	shot := b.upload("shot.png", pictureOf(t, 1, 1))
	b.node.sendErr = nodelink.Errorf(nodelink.CodeUnavailable, "the computer could not get the pictures and files from the hub, try again in a moment")
	b.sayWith(id, "message-2", "look", http.StatusServiceUnavailable, shot.ID)
	b.wantWaiting(id)
	b.node.sendErr = nil
	b.sayWith(id, "message-2", "look", http.StatusAccepted, shot.ID)
	b.wantSent("look", "look")
}

func TestAnUnusedAttachmentGoesAfterADay(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	id := b.idle()
	unused, used := b.upload("unused.png", pictureOf(t, 1, 1)), b.upload("used.png", pictureOf(t, 2, 1))
	taken := b.upload("taken.png", pictureOf(t, 3, 1))
	b.sayWith(id, "message-1", "look", http.StatusAccepted, used.ID)
	b.deliver(id, prompted(3, "look", used.ID))
	b.linked()
	b.sayWith(id, "message-2", "later", http.StatusAccepted, taken.ID)
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+id+"/messages/"+b.waiting(id)[0].ID).Code, http.StatusNoContent)

	b.clock.advance(unusedKeptFor - time.Second)
	sweep := func() {
		if err := b.service.forgetUnused(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	sweep()
	for _, attachment := range []AgentAttachment{unused, used, taken} {
		b.wantStored(attachment.ID, true)
	}
	b.clock.advance(2 * time.Second)
	sweep()
	b.wantStored(unused.ID, false)
	b.wantStored(taken.ID, false)
	b.wantStored(used.ID, true)
}

func TestADeletedSessionTakesItsAttachmentsAlong(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	own, shared := b.upload("own.png", pictureOf(t, 1, 1)), b.upload("shared.png", pictureOf(t, 2, 1))
	first, second := b.startWith("look", own.ID, shared.ID).ID, b.startWith("look", shared.ID).ID
	plain := b.finishOne()
	for _, id := range []string{first, second} {
		b.deliver(id, prompted(1, "look"), state(2, 1, stateIdle))
	}
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+first).Code, http.StatusNoContent)
	b.wantStored(own.ID, false)
	b.wantStored(shared.ID, true)
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+plain).Code, http.StatusNoContent)
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+second).Code, http.StatusNoContent)
	b.wantStored(shared.ID, false)
	if !slices.Equal(b.node.forgot, []string{first, second}) {
		t.Fatalf("the computer forgets %q", b.node.forgot)
	}
}

func TestAttachmentsGoWithTheOutput(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	shot := b.upload("shot.png", pictureOf(t, 1, 1))
	id := b.startWith("look", shot.ID).ID
	b.deliver(id, prompted(1, "look", shot.ID), state(2, 1, stateIdle))
	b.clock.advance(89 * day)
	b.forget()
	b.wantStored(shot.ID, true)
	b.clock.advance(2 * day)
	b.forget()
	b.wantStored(shot.ID, false)
	if !slices.Equal(b.node.forgot, []string{id}) || len(b.session(id).Attachments) != 0 {
		t.Fatalf("the computer forgets %q, the session shows %+v", b.node.forgot, b.session(id).Attachments)
	}
}

func TestAComputerForgetsWhatTheHubNoLongerHas(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Nodes.Capable = map[nodelink.Capability][]string{}
	shot := b.upload("shot.png", pictureOf(t, 1, 1))
	kept, plain := b.startWith("look", shot.ID).ID, b.startOne().ID
	report := nodelink.AgentSync{Instance: instance, Kept: []string{kept, plain, "no id", uuid.Nil.String()}, Running: []nodelink.AgentRun{{SessionID: kept, Run: 1}, {SessionID: plain, Run: 1}}}
	var result nodelink.AgentSyncResult
	if err := b.link(t.Context(), workshop, nodelink.MethodAgentSync, report, &result); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(result.Forget, []string{plain, uuid.Nil.String()}) {
		t.Fatalf("the computer forgets %q", result.Forget)
	}
	if err := b.link(t.Context(), attic, nodelink.MethodAgentSync, nodelink.AgentSync{Instance: instance, Kept: []string{kept}}, &result); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(result.Forget, []string{kept}) {
		t.Fatalf("another computer forgets %q", result.Forget)
	}
}

func TestALostContentTakesItsAttachmentAlong(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	shot := b.upload("shot.png", pictureOf(t, 1, 1))
	id := b.startWith("look", shot.ID).ID
	attachmentID := uuid.MustParse(shot.ID)
	if listed, err := b.service.ListContents(t.Context(), uuid.Nil, 10); err != nil || !slices.Equal(listed, []uuid.UUID{attachmentID}) {
		t.Fatalf("listed %v, %v", listed, err)
	}
	if known, err := b.service.KnownContents(t.Context(), []uuid.UUID{attachmentID, uuid.New()}); err != nil || !slices.Equal(known, []uuid.UUID{attachmentID}) {
		t.Fatalf("known %v, %v", known, err)
	}
	if err := b.service.ForgetContent(t.Context(), attachmentID); err != nil {
		t.Fatal(err)
	}
	if session := b.session(id); len(session.Attachments) != 0 {
		t.Fatalf("the session shows %+v", session.Attachments)
	}
	coretest.WantStatus(t, b.phone.Get("/agent-attachments/"+shot.ID+"/content").Code, http.StatusNotFound)
}
