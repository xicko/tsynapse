package files

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/printed/printedtest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (h *harness) messages() []message {
	h.t.Helper()
	synctest.Wait()
	var messages []message
	for line := range strings.Lines(h.told.String()) {
		var read message
		if err := json.Unmarshal([]byte(line), &read); err != nil {
			h.t.Fatalf("%q is not a message: %v", line, err)
		}
		messages = append(messages, read)
	}
	return messages
}

func TestAFileIsToldWithTheNameItGot(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		write(t, h.directory+"/contract.pdf", "mine")
		hub.store("f1", "contract.pdf", pattern(10, 1))
		hub.waiting[0].SenderName = "phone"
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		if early := h.messages(); len(early) != 0 {
			t.Fatalf("told %+v before others could come", early)
		}
		until.StillAfter(settleTime)
		want := []message{{Title: "contract (2).pdf from phone", Body: h.announcer.place, About: receivedFiles}}
		if got := h.messages(); !slices.Equal(got, want) {
			t.Fatalf("told %+v, want %+v", got, want)
		}
		if strings.Contains(h.logs.String(), "contract") {
			t.Fatalf("the log tells the name: %s", h.logs)
		}
	})
}

func TestManyFilesAreToldInOneMessage(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		for number := range 20 {
			hub.store(fmt.Sprintf("f%02d", number), fmt.Sprintf("%02d.jpg", number), pattern(10, byte(number)))
			hub.waiting[number].SenderName = "phone"
		}
		collected := h.deliveriesFrom(hub)
		collected.collectAll(t.Context(), hub)
		until.StillAfter(settleTime)
		hub.store("g1", "a.txt", pattern(10, 1))
		collected.collectAll(t.Context(), hub)
		h.stop()
		want := []message{
			{Title: "20 new files from phone", Body: "00.jpg, 01.jpg, 02.jpg and 17 more. " + h.announcer.place, About: receivedFiles},
			{Title: "a.txt", Body: h.announcer.place, About: receivedFiles},
		}
		if got := h.messages(); !slices.Equal(got, want) {
			t.Fatalf("told %+v, want %+v", got, want)
		}
	})
}

func TestFilesOfSeveralSendersAreAddedUpWithoutAName(t *testing.T) {
	t.Parallel()
	files := []arrived{
		{name: "a", senderID: "n1", senderName: "phone"},
		{name: "b", senderID: "n1", senderName: "phone"},
		{name: "c", senderID: "n2", senderName: "laptop"},
		{name: "d", senderID: "n1", senderName: "phone"},
	}
	got := newAnnouncer(nil, "/home/someone/Received", nil).messagesFor(files)
	want := []message{{Title: "4 new files", Body: `a, b, c and 1 more. In the folder "Received"`, About: receivedFiles}}
	if !slices.Equal(got, want) {
		t.Fatalf("told %+v, want %+v", got, want)
	}
}

func TestADamagedFileIsNotTold(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		hub.store("f1", "a.txt", pattern(10, 1))
		hub.files["f1"] = pattern(10, 2)
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		until.StillAfter(longestWait)
		if got := h.messages(); len(got) != 0 {
			t.Fatalf("told %+v", got)
		}
	})
}

func TestAServiceTellsNothing(t *testing.T) {
	t.Parallel()
	for _, app := range []bool{true, false} {
		var output printedtest.Buffer
		executor := New(config.Node{HubURL: "http://hub", ReceiveDir: realDirectory(t), StopWithInput: app}, &output, slog.New(slog.DiscardHandler))
		executor.archive = realDirectory(t)
		if err := executor.Available(t.Context()); err != nil {
			t.Fatal(err)
		}
		executor.deliveries.announcer.add(arrived{name: "contract.pdf"})
		executor.Close()
		if told := strings.Contains(output.String(), "contract.pdf"); told != app {
			t.Fatalf("with the app %v, the output is %q", app, output.String())
		}
	}
}
