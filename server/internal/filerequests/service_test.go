package filerequests

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	desk  = "n7"
	phone = "n4"
	path  = "/home/me/gift for Ada.txt"
	key   = "Idempotency-Key: request-1"
)

type bench struct {
	*coretest.Fixture
	service *Service
	logged  *bytes.Buffer
	asked   []nodelink.FileRequest
}

func newBench(t *testing.T, promised nodelink.FilePromised, refusal error) *bench {
	t.Helper()
	b := &bench{Fixture: coretest.New(nil), logged: &bytes.Buffer{}}
	b.Dependencies.Logger = slog.New(slog.NewTextHandler(b.logged, &slog.HandlerOptions{Level: slog.LevelDebug}))
	b.Devices.Items = []core.Device{{ID: coretest.Caller.DeviceID, Name: "laptop"}, {ID: desk, Name: "desk"}, {ID: phone, Name: "phone", ReceivesFiles: true}}
	b.Nodes.Handlers = map[string]coretest.NodeHandler{nodelink.MethodFileRequest: func(nodeID string, parameters any) (any, error) {
		request, isRequest := parameters.(nodelink.FileRequest)
		if nodeID != desk || !isRequest {
			t.Errorf("%s was asked for %+v", nodeID, parameters)
		}
		b.asked = append(b.asked, request)
		return promised, refusal
	}}
	b.service = New(b.Dependencies)
	return b
}

func (b *bench) ask(t *testing.T, caller identity.Caller, body map[string]any) (int, []byte) {
	t.Helper()
	response := coretest.Serve(t, b.service, caller).Post("/file-requests", key, body)
	return response.Code, response.Body.Bytes()
}

var small = nodelink.FilePromised{Name: "gift for Ada.txt", SizeBytes: 12}

func TestAFileComesToTheDeviceThatAsks(t *testing.T) {
	t.Parallel()
	b := newBench(t, small, nil)
	b.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityFiles: {coretest.Caller.DeviceID}}
	status, body := b.ask(t, coretest.Caller, map[string]any{"nodeId": desk, "path": path, "largestBytes": 1000})
	coretest.WantStatus(t, status, http.StatusOK)
	want := FileRequest{Name: small.Name, SizeBytes: 12, Sent: true, RecipientID: coretest.Caller.DeviceID}
	if answer := coretest.Decode[FileRequest](t, body); answer != want {
		t.Fatalf("the answer is %s", body)
	}
	if asked := b.asked[0]; asked != (nodelink.FileRequest{Key: "request-1", Path: path, RecipientID: coretest.Caller.DeviceID, KeepSeconds: 604800, LargestBytes: 1000, OnlyHarmless: true}) {
		t.Errorf("the computer was asked for %+v", asked)
	}
	if entries := b.Audit.Entries(); len(entries) != 1 || entries[0] != (coretest.AuditEntry{Action: "file.request", Target: "n7:n1", Outcome: core.Succeeded}) {
		t.Errorf("the audit log has %+v", entries)
	}
	if published := b.Events.Published(); len(published)+b.logged.Len() > 0 {
		t.Errorf("a request left %v and %s", published, b.logged)
	}
}

func TestWhoGetsTheFile(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		caller    string
		to        string
		recipient string
		status    int
	}{
		"a browser that receives nothing": {"n1", "", "", http.StatusOK},
		"the same browser by its id":      {"n1", "n1", "", http.StatusOK},
		"a phone that receives files":     {phone, "", phone, http.StatusOK},
		"another device":                  {"n1", phone, phone, http.StatusOK},
		"a device that nobody knows":      {"n1", "n99", "", http.StatusUnprocessableEntity},
		"the computer that has it":        {"n1", desk, "", http.StatusUnprocessableEntity},
		"the computer asks itself":        {desk, "", "", http.StatusUnprocessableEntity},
	} {
		b := newBench(t, small, nil)
		caller := coretest.Caller
		caller.DeviceID = test.caller
		status, body := b.ask(t, caller, map[string]any{"nodeId": desk, "path": path, "to": test.to})
		if status != test.status {
			t.Errorf("%s = %d %s, want %d", name, status, body, test.status)
			continue
		}
		if wasAsked := len(b.asked) == 1; wasAsked != (status == http.StatusOK) {
			t.Errorf("%s asked the computer %d times", name, len(b.asked))
		}
		if status == http.StatusOK && b.asked[0].RecipientID != test.recipient {
			t.Errorf("%s sends it to %q, want %q", name, b.asked[0].RecipientID, test.recipient)
		}
	}
}

func TestALargeFileIsNotSentUnasked(t *testing.T) {
	t.Parallel()
	b := newBench(t, nodelink.FilePromised{Name: "disk.img", SizeBytes: 2e10, TooLarge: true}, nil)
	status, body := b.ask(t, coretest.Caller, map[string]any{"nodeId": desk, "path": path, "largestBytes": 1000000000})
	if answer := coretest.Decode[FileRequest](t, body); status != http.StatusOK || answer.Sent || answer.SizeBytes != 2e10 {
		t.Errorf("a large file = %d %s", status, body)
	}
	if entries := b.Audit.Entries(); len(entries) > 0 {
		t.Errorf("nothing was sent, and the audit log has %+v", entries)
	}
}

func TestAFileThatDoesNotComeSaysWhy(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		promised nodelink.FilePromised
		refusal  error
		status   int
		says     string
	}{
		"gone":           {refusal: nodelink.Errorf(nodelink.CodeNotFound, "it is no longer there"), status: http.StatusNotFound, says: "no longer there"},
		"a folder":       {refusal: nodelink.Errorf(nodelink.CodeInvalid, "it is a folder"), status: http.StatusUnprocessableEntity, says: "a folder"},
		"away":           {refusal: nodelink.ErrDisconnected, status: http.StatusServiceUnavailable, says: "not connected"},
		"an old version": {refusal: nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"), status: http.StatusConflict, says: "files:older-node"},
		"over the most":  {promised: nodelink.FilePromised{Name: "disk.img", SizeBytes: largestFile + 1, TooLarge: true}, status: http.StatusRequestEntityTooLarge, says: "64 GB"},
	} {
		b := newBench(t, test.promised, test.refusal)
		status, body := b.ask(t, coretest.Caller, map[string]any{"nodeId": desk, "path": path})
		if status != test.status || !strings.Contains(string(body), test.says) {
			t.Errorf("%s = %d %s, want %d", name, status, body, test.status)
		}
		if entries := b.Audit.Entries(); len(entries) != 1 || entries[0] != (coretest.AuditEntry{Action: "file.request", Target: "n7:hub", Outcome: core.Failed}) {
			t.Errorf("%s: the audit log has %+v", name, entries)
		}
		if b.logged.Len() > 0 {
			t.Errorf("%s was logged as %s", name, b.logged)
		}
	}
	b := newBench(t, small, nil)
	if status, body := b.ask(t, identity.Caller{DeviceID: "n2", Tags: []string{"tag:server"}}, map[string]any{"nodeId": desk, "path": path}); status != http.StatusForbidden || len(b.asked) > 0 {
		t.Errorf("a device without a login = %d %s", status, body)
	}
}

func TestTheOwnerHearsOfAFileThatFailedLater(t *testing.T) {
	t.Parallel()
	b := newBench(t, small, nil)
	report := func(sent nodelink.FileNotSent) error {
		body, err := json.Marshal(sent)
		if err != nil {
			t.Fatal(err)
		}
		_, err = b.service.LinkHandlers(desk)[nodelink.MethodFileNotSent](t.Context(), body, nil)
		return err
	}
	if err := errors.Join(
		report(nodelink.FileNotSent{Name: "disk.img", RecipientID: phone, Reason: "there is not enough free space on the hub"}),
		report(nodelink.FileNotSent{Name: "disk.img", Reason: "it changed while it was sent"}),
	); err != nil {
		t.Fatal(err)
	}
	told := b.Push.Sent()
	if len(told) != 2 || told[0].Title.String() != "desk did not send a file" || told[0].Body.String() != "disk.img did not reach phone: there is not enough free space on the hub." ||
		told[1].Body.String() != "disk.img did not reach the hub: it changed while it was sent." || told[0].Key == told[1].Key || !told[0].OnlyPushed {
		t.Fatalf("the owner was told %+v", told)
	}
	for _, strange := range []nodelink.FileNotSent{{Reason: "no name"}, {Name: "no reason"}, {Name: "a\x00b", Reason: "zero"}, {Name: "long", Reason: strings.Repeat("a", 301)}} {
		if err := report(strange); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%+v = %v", strange, err)
		}
	}
	if len(b.Push.Sent()) != 2 {
		t.Error("a report that is not valid was shown")
	}
}

func TestAKeyThatIsRequestedNeedsThePhone(t *testing.T) {
	t.Parallel()
	const hidden, link = "/home/me/.ssh/id_ed25519", "/home/me/a link to it"
	b := newBench(t, small, nil)
	b.Consents.Phones = []string{phone}
	b.Nodes.Handlers[nodelink.MethodFileRequest] = func(_ string, parameters any) (any, error) {
		request, _ := parameters.(nodelink.FileRequest)
		b.asked = append(b.asked, request)
		return nodelink.FilePromised{Name: "key", SizeBytes: 12, IsPrivate: request.OnlyHarmless && request.Path == link}, nil
	}
	want := func(name string, caller identity.Caller, nodeID, path string, status, sent int) {
		t.Helper()
		b.asked = nil
		body := map[string]any{"nodeId": nodeID, "path": path, "to": phone}
		if got, answer := b.ask(t, caller, body); got != status || len(b.asked) != sent {
			t.Errorf("%s = %d %s, and the computer was asked %+v", name, got, answer, b.asked)
		}
	}
	want("a harmless file", coretest.Caller, desk, path, http.StatusOK, 1)
	want("a key", coretest.Caller, desk, hidden, http.StatusForbidden, 0)
	want("a link to a key", coretest.Caller, desk, link, http.StatusForbidden, 1)
	want("a key of the own computer", coretest.Caller, coretest.Caller.DeviceID, hidden, http.StatusOK, 1)
	asked := b.Consents.Asked()
	if len(asked) != 2 || asked[0].Detail != hidden || asked[1].Detail != link {
		t.Errorf("the phone was asked %+v", asked)
	}
	b.Consents.Phones = nil
	want("a link that the phone allowed", coretest.Caller, desk, link, http.StatusOK, 2)
	if last := b.asked[1]; last.OnlyHarmless {
		t.Errorf("after the approval the computer was asked %+v", last)
	}
}
