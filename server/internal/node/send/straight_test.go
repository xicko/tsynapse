package send

import (
	"bytes"
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"
)

const introductions = "POST /api/v1/upload-introductions"

type bench struct {
	hub, computer *storage
	sender        *Sender
	uploadID      uuid.UUID
	proof         string
}

func newBench(t *testing.T, size int64) *bench {
	t.Helper()
	b := &bench{hub: newStorage(t), computer: newStorage(t), proof: "it is me"}
	b.computer.proof, b.computer.key = "it is me", "let me in"
	b.uploadID = b.computer.put(size)
	next := b.hub.server.Config.Handler
	b.hub.server.Config.Handler = http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method+" "+request.URL.Path != introductions || b.hub.refusalFor(introductions) != 0 {
			next.ServeHTTP(response, request)
			return
		}
		_ = json.NewEncoder(response).Encode(introduction{
			ComputerURL: b.computer.server.URL, UploadID: b.uploadID, SenderKey: b.computer.key, ReceiverKey: b.proof,
		})
	})
	b.sender = newSender(t, b.hub)
	return b
}

func TestAFileGoesStraightToAComputer(t *testing.T) {
	t.Parallel()
	content := someContent(4500)
	b := newBench(t, 4500)
	parcel := Parcel{Path: write(t, content), Recipient: Recipient{ID: thisComputer}}
	if way, err := b.sender.Send(t.Context(), parcel); way != Direct || err != nil {
		t.Fatalf("Send() = %q, %v", way, err)
	}
	if !bytes.Equal(b.computer.only().content.Bytes(), content) || len(b.hub.uploads) != 0 {
		t.Fatal("the file is not only on the computer")
	}
	if way, err := b.sender.Send(t.Context(), parcel); way != Earlier || err != nil {
		t.Fatalf("the second command gives %q, %v", way, err)
	}
}

func TestManyFilesShareOneConnectionToAComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t, 3000)
	callers := map[string]bool{}
	next := b.computer.server.Config.Handler
	b.computer.server.Config.Handler = http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		callers[request.RemoteAddr] = true
		next.ServeHTTP(response, request)
	})
	for range 3 {
		b.uploadID = b.computer.put(3000)
		if way, err := b.sender.Send(t.Context(), Parcel{Path: write(t, someContent(3000)), Recipient: Recipient{ID: thisComputer}}); way != Direct || err != nil {
			t.Fatalf("Send() = %q, %v", way, err)
		}
	}
	if len(callers) != 1 {
		t.Fatalf("three files took %d connections, want 1", len(callers))
	}
}

func TestADirectFileSurvivesInterruptions(t *testing.T) {
	t.Parallel()
	content := someContent(4500)
	b := newBench(t, 4500)
	b.computer.append = func(count int) (int64, int) {
		if count%2 == 0 {
			return 100, http.StatusBadGateway
		}
		return 1000, 0
	}
	way, err := b.sender.Send(t.Context(), Parcel{Path: write(t, content), Recipient: Recipient{ID: thisComputer}})
	if way != Direct || err != nil {
		t.Fatalf("Send() = %q, %v", way, err)
	}
	if !bytes.Equal(b.computer.only().content.Bytes(), content) {
		t.Fatal("something else arrived")
	}
}

func TestTheHubTakesWhatDoesNotGetThrough(t *testing.T) {
	t.Parallel()
	for name, arrange := range map[string]func(b *bench){
		"the computer is off":                    func(b *bench) { b.hub.refuse[introductions] = http.StatusServiceUnavailable },
		"an older computer takes nothing itself": func(b *bench) { b.hub.refuse[introductions] = http.StatusNotFound },
		"the computer cannot be reached":         func(b *bench) { b.computer.server.Close() },
		"something else answers there":           func(b *bench) { b.proof = "another one" },
		"nothing moves": func(b *bench) {
			b.computer.append = func(int) (int64, int) { return 0, http.StatusBadGateway }
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			content := someContent(4500)
			b := newBench(t, 4500)
			arrange(b)
			way, err := b.sender.Send(t.Context(), Parcel{Path: write(t, content), Recipient: Recipient{ID: thisComputer}})
			if way != Through || err != nil {
				t.Fatalf("Send() = %q, %v", way, err)
			}
			found := b.hub.only()
			if !bytes.Equal(found.content.Bytes(), content) || found.about["recipientId"] != thisComputer {
				t.Fatalf("the hub got %v", found.about)
			}
			if b.computer.uploads[b.uploadID].ReceivedBytes != 0 {
				t.Fatal("the computer got a part")
			}
		})
	}
}

func TestAComputerWithoutRoomSaysWhy(t *testing.T) {
	t.Parallel()
	b := newBench(t, 4500)
	next, answers := b.hub.server.Config.Handler, []string{"The computer cannot take the file: it has no room for this file", "tsynapse on the computer is not connected"}
	b.hub.server.Config.Handler = http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method+" "+request.URL.Path != introductions || len(answers) == 0 {
			next.ServeHTTP(response, request)
			return
		}
		response.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(response).Encode(map[string]string{"detail": answers[0]})
		answers = answers[1:]
	})
	for index, want := range []string{"it has no room for this file", "", ""} {
		parcel := Parcel{Path: write(t, someContent(4500)), Recipient: Recipient{ID: thisComputer}, Again: true}
		if _, err := b.sender.Send(t.Context(), parcel); err != nil {
			t.Fatal(err)
		}
		if got := b.sender.WhyNotTaken(thisComputer); got != want {
			t.Errorf("after file %d the reason is %q, want %q", index+1, got, want)
		}
	}
}

func TestADeviceIsFoundByItsName(t *testing.T) {
	t.Parallel()
	sender := newSender(t, newStorage(t))
	takers, err := sender.Takers(t.Context())
	if err != nil || !slices.Equal(namesOf(takers), []string{"Desk", "pocket", "pocket two"}) {
		t.Fatalf("devices that take files: %+v, %v", takers, err)
	}
	for name, want := range map[string]string{"desk": thisComputer, "DESK": thisComputer, "studio": thisComputer, "de": thisComputer, "pocket": "n4", "n5": "n5"} {
		if found, err := sender.FindRecipient(t.Context(), name); err != nil || found.ID != want {
			t.Errorf("%q is %+v, %v", name, found, err)
		}
	}
	for name, reason := range map[string]string{
		"laptop":    "nothing was sent: laptop is this computer. Devices that take files: Desk, pocket, pocket two",
		"nowhere":   `nothing was sent: there is no device "nowhere". Devices that take files: Desk, pocket, pocket two`,
		"":          `nothing was sent: there is no device "". Devices that take files: Desk, pocket, pocket two`,
		"old phone": "nothing was sent: old phone does not take files. Devices that take files: Desk, pocket, pocket two",
		"poc":       `nothing was sent: "poc" can be pocket or pocket two. Write more of the name`,
		"l":         `nothing was sent: "l" can be Desk or old phone. Write more of the name`,
	} {
		if _, err := sender.FindRecipient(t.Context(), name); err == nil || err.Error() != reason {
			t.Errorf("%q gives %v", name, err)
		}
	}
}
