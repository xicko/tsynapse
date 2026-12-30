package files

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const computer = "n2"

func newHarnessWithComputer(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.fixture.Devices.Items = []core.Device{
		{ID: coretest.Caller.DeviceID, Name: "phone.example.ts.net", OwnName: "My phone", Address: netip.MustParseAddr("100.64.0.1")},
		{ID: computer, Address: netip.MustParseAddr("100.64.0.2")},
		{ID: "n-moved"},
	}
	return h
}

func (h *harness) introduce(key string, fields map[string]any) answer {
	h.t.Helper()
	encoded, err := json.Marshal(fields)
	if err != nil {
		h.t.Fatal(err)
	}
	headers := map[string]string{"Content-Type": "application/json"}
	if key != "" {
		headers["Idempotency-Key"] = key
	}
	return h.call(http.MethodPost, "/upload-introductions", headers, bytes.NewReader(encoded))
}

func forComputer(changes map[string]any) map[string]any {
	fields := map[string]any{"recipientId": computer, "name": "a.txt", "sizeBytes": 10, "sha256": hashOf(pattern(10, 1))}
	for name, value := range changes {
		if value == nil {
			delete(fields, name)
			continue
		}
		fields[name] = value
	}
	return fields
}

func TestAnIntroductionNamesTheSenderAndTheAddress(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	var asked []nodelink.FileExpect
	expiresAt := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	h.fixture.Nodes.Handlers[nodelink.MethodFilesExpect] = func(nodeID string, parameters any) (any, error) {
		wanted, valid := parameters.(nodelink.FileExpect)
		if !valid || nodeID != computer {
			t.Errorf("%s was asked for %v", nodeID, parameters)
		}
		asked = append(asked, wanted)
		return nodelink.FileExpected{UploadID: "u1", Port: 4100, SenderKey: "s", ReceiverKey: "r", ExpiresAt: expiresAt}, nil
	}
	got := h.introduce(requestKey, forComputer(nil))
	h.want(got, http.StatusOK)
	want := Introduction{ComputerURL: "http://100.64.0.2:4100", UploadID: "u1", SenderKey: "s", ReceiverKey: "r", ExpiresAt: expiresAt}
	if introduced := coretest.Decode[Introduction](t, got.body); introduced != want {
		t.Fatalf("introduced = %+v, want %+v", introduced, want)
	}
	wanted := nodelink.FileExpect{
		SenderID: coretest.Caller.DeviceID, SenderName: "My phone", Key: requestKey, Name: "a.txt", SizeBytes: 10,
		SHA256: hashOf(pattern(10, 1)), Address: netip.MustParseAddr("100.64.0.2"),
	}
	if len(asked) != 1 || asked[0] != wanted {
		t.Fatalf("the computer was asked for %+v, want %+v", asked, wanted)
	}
	if entries := h.fixture.Audit.Entries(); !slices.Equal(entries, []coretest.AuditEntry{{Action: introduceAction, Target: computer, Outcome: core.Succeeded}}) {
		t.Fatalf("audit = %+v", entries)
	}
	if page := coretest.Decode[page](t, h.get("/files").body); len(page.Items) != 0 {
		t.Fatalf("an introduction left %+v on the hub", page.Items)
	}
}

func TestAnIntroductionThatFailsSaysWhy(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	h.want(h.introduce(requestKey, forComputer(nil)), http.StatusServiceUnavailable)
	h.fixture.Nodes.Handlers[nodelink.MethodFilesExpect] = func(string, any) (any, error) {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "it has no space for this file")
	}
	got := h.introduce(requestKey, forComputer(nil))
	h.want(got, http.StatusServiceUnavailable)
	if !strings.Contains(string(got.body), "no space") {
		t.Fatalf("the answer hides the reason: %s", got.body)
	}
	h.want(h.introduce(requestKey, forComputer(map[string]any{"recipientId": "n-moved"})), http.StatusServiceUnavailable)
	failed := coretest.AuditEntry{Action: introduceAction, Target: computer, Outcome: core.Failed}
	moved := coretest.AuditEntry{Action: introduceAction, Target: "n-moved", Outcome: core.Failed}
	if entries := h.fixture.Audit.Entries(); !slices.Equal(entries, []coretest.AuditEntry{failed, failed, moved}) {
		t.Fatalf("audit = %+v", entries)
	}
}

func TestAnIntroductionNeedsTheRightDetails(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	h.fixture.Nodes.Handlers[nodelink.MethodFilesExpect] = func(string, any) (any, error) {
		t.Error("a computer was asked")
		return nodelink.FileExpected{}, nil
	}
	h.want(h.introduce("", forComputer(nil)), http.StatusUnprocessableEntity)
	h.want(h.introduce("short", forComputer(nil)), http.StatusUnprocessableEntity)
	for name, changes := range map[string]map[string]any{
		"no computer":         {"recipientId": nil},
		"the sender itself":   {"recipientId": coretest.Caller.DeviceID},
		"an unknown computer": {"recipientId": "n404"},
		"no name":             {"name": nil},
		"a zero in the name":  {"name": "a\x00"},
		"no bytes":            {"sizeBytes": 0},
		"too many bytes":      {"sizeBytes": 68719476737},
		"no hash":             {"sha256": nil},
		"a short hash":        {"sha256": "ab"},
		"an unknown shelf":    {"shelf": map[string]any{"kind": "hologram", "takenAt": "2026-12-20T18:02:00Z"}},
		"a shelf without day": {"shelf": map[string]any{"kind": "screenshot"}},
		"a shelf in a group": {
			"shelf": map[string]any{"kind": "screenshot", "takenAt": "2026-12-20T18:02:00Z"},
			"group": map[string]any{"key": "group-0001", "name": "Trip", "count": 2},
		},
	} {
		if got := h.introduce(requestKey, forComputer(changes)); got.status != http.StatusUnprocessableEntity {
			t.Errorf("an introduction with %s got %d: %s", name, got.status, got.body)
		}
	}
	if entries := h.fixture.Audit.Entries(); len(entries) != 0 {
		t.Fatalf("audit = %+v", entries)
	}
}

func TestAnIntroductionPassesOnTheShelf(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	takenAt := time.Date(2026, 12, 20, 18, 2, 0, 0, time.UTC)
	for _, known := range []bool{true, false} {
		h.fixture.Nodes.Handlers[nodelink.MethodFilesExpect] = func(_ string, parameters any) (any, error) {
			wanted, _ := parameters.(nodelink.FileExpect)
			if wanted.Shelf == nil || *wanted.Shelf != (nodelink.FileShelf{Kind: nodelink.ShelfScreenshot, TakenAt: takenAt}) {
				t.Errorf("the computer was asked for the shelf %+v", wanted.Shelf)
			}
			return nodelink.FileExpected{UploadID: "u1", Port: 4100, Shelved: known}, nil
		}
		got := h.introduce(requestKey, forComputer(map[string]any{"shelf": map[string]any{"kind": "screenshot", "takenAt": takenAt}}))
		h.want(got, http.StatusOK)
		if introduced := coretest.Decode[Introduction](t, got.body); introduced.Shelved != known {
			t.Fatalf("shelved = %t, want %t", introduced.Shelved, known)
		}
	}
}

func TestAnIntroductionPassesOnTheFolderOfTheCamera(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	takenAt := time.Date(2026, 12, 20, 18, 2, 0, 0, time.UTC)
	h.fixture.Nodes.Handlers[nodelink.MethodFilesExpect] = func(_ string, parameters any) (any, error) {
		wanted, _ := parameters.(nodelink.FileExpect)
		if wanted.Shelf == nil || *wanted.Shelf != (nodelink.FileShelf{Kind: nodelink.ShelfCamera, Folder: "Photos/Pocket phone", TakenAt: takenAt}) {
			t.Errorf("the computer was asked for the shelf %+v", wanted.Shelf)
		}
		return nodelink.FileExpected{UploadID: "u1", Port: 4100, Shelved: true}, nil
	}
	for _, sent := range []struct {
		kind, folder string
		status       int
	}{
		{"camera", "Photos/Pocket phone", http.StatusOK},
		{"camera", "../Photos", http.StatusUnprocessableEntity},
		{"camera", "/Photos", http.StatusUnprocessableEntity},
		{"camera", "Photos\x00", http.StatusUnprocessableEntity},
		{"screenshot", "Photos", http.StatusUnprocessableEntity},
		{"hologram", "", http.StatusUnprocessableEntity},
	} {
		shelf := map[string]any{"kind": sent.kind, "folder": sent.folder, "takenAt": takenAt}
		h.want(h.introduce(requestKey, forComputer(map[string]any{"shelf": shelf})), sent.status)
	}
}
