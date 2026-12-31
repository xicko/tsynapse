package backups

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/backup"
	"github.com/xicko/tsynapse/server/internal/backuplink"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	keeperID = "nDESK2CNTRL"
	otherID  = "nLAPTOP3CNTRL"
)

func (h *harness) allow(nodeIDs ...string) {
	h.trust.Nodes = nil
	for _, nodeID := range nodeIDs {
		h.trust.Nodes = append(h.trust.Nodes, core.TrustedNode{ID: nodeID, Name: "name of " + nodeID, Connected: true})
	}
}

func (h *harness) report(t *testing.T, nodeID string, copied backuplink.Copied) error {
	t.Helper()
	body, err := json.Marshal(copied)
	if err != nil {
		t.Fatal(err)
	}
	_, err = h.service.LinkHandlers(nodeID)[backuplink.MethodCopied](t.Context(), body, nil)
	return err
}

func (h *harness) newest(t *testing.T) backuplink.Newest {
	t.Helper()
	newest, err := h.service.newest(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return newest
}

func (h *harness) watch(t *testing.T) {
	t.Helper()
	if err := h.service.watchCopies(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func (h *harness) store(t *testing.T, content string) (id uuid.UUID, checksum string) {
	t.Helper()
	id = uuid.Must(uuid.NewV7())
	digest := sha256.Sum256([]byte(content))
	h.run(t, "INSERT INTO files (id, device_id, name, size_bytes, received_bytes, sha256, completed_at) VALUES ($1, 'n', 'a file', $2, $2, $3, now())", id, len(content), digest[:])
	h.write(t, id.String(), content)
	return id, hex.EncodeToString(digest[:])
}

func TestOnlyAComputerThatWasAllowedGetsBackups(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	_, checksum := hub.store(t, "a photo")
	hub.look(t)
	name := hub.newest(t).Name
	for _, path := range []string{"/backups/" + name + "/content", "/backup-contents/" + checksum} {
		coretest.WantStatus(t, hub.api.Get(path).Code, http.StatusForbidden)
	}
	hub.Nodes.Capable = map[nodelink.Capability][]string{backuplink.Capability: {coretest.Caller.DeviceID}}
	whole := hub.api.Get("/backups/" + name + "/content")
	coretest.WantStatus(t, whole.Code, http.StatusOK)
	if int64(whole.Body.Len()) != hub.newest(t).Size {
		t.Fatalf("got %d bytes, want %d", whole.Body.Len(), hub.newest(t).Size)
	}
	if rest := hub.api.Get("/backup-contents/" + checksum + "?offset=2"); rest.Code != http.StatusOK || rest.Body.String() != "photo" {
		t.Fatalf("the rest is %d %q", rest.Code, rest.Body)
	}
	for path, want := range map[string]int{
		"/backup-contents/" + checksum + "?offset=8":       http.StatusRequestedRangeNotSatisfiable,
		"/backup-contents/" + strings.Repeat("00", 32):     http.StatusNotFound,
		"/backup-contents/short":                           http.StatusUnprocessableEntity,
		"/backups/tsynapse-2020-01-01T000000Z.tar/content": http.StatusNotFound,
		"/backups/.lock/content":                           http.StatusNotFound,
		"/backups/..%2F..%2F.tsynapse/content":             http.StatusNotFound,
		"/backups/" + name + "/content?offset=-1":          http.StatusUnprocessableEntity,
	} {
		if response := hub.api.Get(path); response.Code != want {
			t.Errorf("%s = %d, want %d", path, response.Code, want)
		}
	}
}

func TestANewBackupIsToldToTheComputersThatKeepCopies(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	var told []string
	hub.Nodes.Capable = map[nodelink.Capability][]string{backuplink.Capability: {keeperID, otherID}}
	hub.Nodes.Handlers = map[string]coretest.NodeHandler{backuplink.MethodLook: func(nodeID string, _ any) (any, error) {
		if hub.newest(t).Name == "" {
			t.Error("told before the backup was there")
		}
		told = append(told, nodeID)
		return struct{}{}, nil
	}}
	if newest := hub.newest(t); newest.Name != "" || newest.HubID == "" {
		t.Fatalf("a hub without a backup answers %+v", newest)
	}
	hub.look(t)
	if !slices.Equal(told, []string{keeperID, otherID}) {
		t.Fatalf("told %v", told)
	}
}

func TestTheBackupFromBeforeARestoreIsNotTheNewest(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	err := hub.service.withVault(func(vault *backup.Vault) error {
		_, err := vault.Save(t.Context(), hub.service.place, backup.Request{Version: "1", Now: hub.now, Reason: backup.BeforeRestore})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if newest := hub.newest(t); newest.Name != "" {
		t.Fatalf("a computer would keep %+v", newest)
	}
	hub.passes(time.Minute)
	hub.look(t)
	if newest := hub.newest(t); !newest.CreatedAt.Equal(hub.now) {
		t.Fatalf("after the restore the newest is %+v", newest)
	}
}

func TestTheLastCopyIsShownForEachComputer(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	hub.look(t)
	first := hub.newest(t).Name
	hub.allow(keeperID, otherID)
	hub.watch(t)
	if err := hub.report(t, otherID, backuplink.Copied{Name: first}); err != nil {
		t.Fatal(err)
	}
	copiedAt := hub.now
	hub.passes(time.Hour)
	for _, copied := range []backuplink.Copied{{Name: first}, {Name: first, Problem: "the disk\x00 is full"}} {
		if err := hub.report(t, otherID, copied); err != nil {
			t.Fatal(err)
		}
	}
	keepers := hub.state(t).Copies.Keepers
	if len(keepers) != 2 || keepers[0].NodeID != otherID || keepers[0].Problem != "the disk  is full" || keepers[0].Backup != first {
		t.Fatalf("keepers %+v", keepers)
	}
	if !keepers[0].CopiedAt.Equal(copiedAt) || keepers[1].CopiedAt != nil || keepers[1].Name != "name of "+keeperID {
		t.Fatalf("keepers %+v, want a copy at %v", keepers, copiedAt)
	}
	hub.allow(keeperID)
	if keepers := hub.state(t).Copies.Keepers; len(keepers) != 1 || keepers[0].NodeID != keeperID {
		t.Fatalf("a computer that may no longer keep copies is listed: %+v", keepers)
	}
	for _, wrong := range []backuplink.Copied{{}, {Name: "../secret"}, {Name: first, Problem: "x", Unusable: make([]string, mostSuspects+1)}} {
		if err := hub.report(t, keeperID, wrong); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Fatalf("a wrong report gives %v", err)
		}
	}
}

func TestTheOwnerHearsOnceWhenThereWasNoCopyFor7Days(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	hub.look(t)
	live := func(days int) {
		for range days * 4 {
			hub.passes(6 * time.Hour)
			hub.look(t)
			hub.watch(t)
		}
	}
	live(20)
	if found := hub.copiesFinding(t); found.Level != 0 || hub.state(t).Copies.Late {
		t.Fatalf("without a computer that keeps copies %+v", found)
	}
	hub.allow(keeperID)
	hub.watch(t)
	live(6)
	if hub.state(t).Copies.Late {
		t.Fatal("late after 6 days")
	}
	live(10)
	found := hub.copiesFinding(t)
	if found.Level != 1 || !found.Sure || !strings.Contains(found.Action.String(), "name of "+keeperID) || !hub.state(t).Copies.Late {
		t.Fatalf("found %+v", found)
	}
	if err := hub.report(t, keeperID, backuplink.Copied{Name: hub.newest(t).Name}); err != nil {
		t.Fatal(err)
	}
	live(6)
	if found := hub.copiesFinding(t); found.Level != 0 || hub.state(t).Copies.Late {
		t.Fatalf("late 6 days after a copy: %+v", found)
	}
	live(3)
	if found := hub.copiesFinding(t); found.Level != 1 {
		t.Fatalf("found %+v 9 days after a copy", found)
	}
	hub.allow()
	live(10)
	if found := hub.copiesFinding(t); found.Level != 0 || hub.state(t).Copies.Late {
		t.Fatalf("after nobody may keep copies %+v", found)
	}
}

func TestADamagedFileThatAComputerFoundLeadsToANewBackup(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	id, checksum := hub.store(t, "a photo")
	hub.look(t)
	first := hub.newest(t).Name
	hub.write(t, id.String(), "a photu")
	hub.passes(time.Hour)
	unusable := backuplink.Copied{Name: first, Problem: "1 file is damaged", Unusable: []string{checksum}}
	if err := hub.report(t, keeperID, unusable); err != nil {
		t.Fatal(err)
	}
	hub.look(t)
	second := hub.newest(t).Name
	if second == first || hub.state(t).LostFiles != 1 {
		t.Fatalf("the newest backup is %s, state %+v", second, hub.state(t))
	}
	hub.passes(time.Hour)
	if err := hub.report(t, keeperID, unusable); err != nil {
		t.Fatal(err)
	}
	hub.look(t)
	if third := hub.newest(t).Name; third != second {
		t.Fatal("the same report leads to one backup after the other")
	}
}

func TestTheQuestionAboutCopiesIsAnsweredOnce(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	if hub.state(t).Copies.Asked {
		t.Fatal("answered before anybody was asked")
	}
	coretest.WantStatus(t, hub.api.Patch("/backup-settings", map[string]any{"copiesAsked": true}).Code, http.StatusOK)
	if state := hub.state(t); !state.Copies.Asked || !state.Enabled {
		t.Fatalf("state %+v", state)
	}
}
