package files

import (
	"bytes"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
)

const maker = "nMAKER"

func (h *harness) shelved(name string, content []byte) core.Copy {
	h.t.Helper()
	id, got := h.shelve(bytes.NewReader(content))
	h.want(got, http.StatusNoContent)
	sum, err := hex.DecodeString(hashOf(content))
	if err != nil {
		h.t.Fatal(err)
	}
	return core.Copy{ContentID: uuid.MustParse(id), Name: name, MediaType: "text/html", SizeBytes: int64(len(content)), SHA256: sum, DeviceID: maker, ProjectName: "shop"}
}

func (h *harness) keep(wanted core.Copy) core.StoredFile {
	h.t.Helper()
	kept, err := h.service.Keep(h.t.Context(), wanted)
	if err != nil {
		h.t.Fatal(err)
	}
	return kept
}

func TestACopyOfAContentIsAFileOfItsOwn(t *testing.T) {
	t.Parallel()
	h := newShelf(t)
	page := []byte("<!doctype html><title>Plan</title><p>first this</p>")
	wanted := h.shelved("The plan: 1/2.html", page)
	kept := h.keep(wanted)
	h.service.Discard(wanted.ContentID)
	h.sweep()

	file := h.file(kept.ID.String())
	if file.Name != "The plan_ 1_2.html" || kept.Name != file.Name || kept.WasThere || file.DeviceID != maker || file.ProjectName != "shop" || !file.IsPage || file.ExpiresAt != nil || file.SHA256 != hashOf(page) {
		t.Fatalf("the copy is %+v, answered as %+v", file, kept)
	}
	if got := h.get("/files/" + file.ID + "/content"); got.status != http.StatusOK || !bytes.Equal(got.body, page) {
		t.Fatalf("the copy has %d bytes and answers %d", len(got.body), got.status)
	}
	if told := h.events.count(events.FileCreated, file.ID); told != 1 {
		t.Errorf("the lists heard of it %d times", told)
	}
	h.service.endMessages()
	if pushed := h.fixture.Push.Sent(); len(pushed) != 0 {
		t.Errorf("a copy that the owner made was announced: %+v", pushed)
	}
}

func TestATextThatTheHubWroteIsAFile(t *testing.T) {
	t.Parallel()
	h := newShelf(t)
	text := []byte("# Cart\n\n> fix it\n")
	kept := h.keep(core.Copy{Written: text, Name: "Cart.md", MediaType: "text/markdown", DeviceID: maker, ProjectName: "shop"})
	file := h.file(kept.ID.String())
	if file.Name != "Cart.md" || file.SHA256 != hashOf(text) || file.SizeBytes != int64(len(text)) {
		t.Fatalf("the file is %+v", file)
	}
	if got := h.get("/files/" + file.ID + "/content"); got.status != http.StatusOK || !bytes.Equal(got.body, text) {
		t.Fatalf("the file has %q and answers %d", got.body, got.status)
	}
	if again := h.keep(core.Copy{Written: text, Name: "Again.md"}); !again.WasThere || again.ID != kept.ID {
		t.Fatalf("the same text is kept twice: %+v", again)
	}
}

func TestTheSameContentIsKeptOnce(t *testing.T) {
	t.Parallel()
	h := newShelf(t)
	content := []byte("the same text")
	loose := h.store("notes.txt", content)
	if again := h.keep(h.shelved("Other.html", content)); !again.WasThere || again.ID.String() != loose.ID || again.Name != "notes.txt" {
		t.Fatalf("the hub answered %+v", again)
	}
	h.want(h.remove("/files/"+loose.ID), http.StatusNoContent)
	first := h.keep(h.shelved("Other.html", content))
	if first.WasThere {
		t.Fatal("a deleted file counts as kept")
	}
	soonGone := h.create(map[string]any{"name": "soon.txt", "sizeBytes": 4, "keepSeconds": 3600})
	h.wantAppended(h.append(soonGone.ID, 0, []byte("soon")), 4, "complete")
	if kept := h.keep(h.shelved("Soon.html", []byte("soon"))); kept.WasThere {
		t.Fatal("a file that expires counts as kept")
	}
}

func TestATakenNameGetsANumber(t *testing.T) {
	t.Parallel()
	h := newShelf(t)
	h.store("report.html", []byte("mine"))
	h.store("Report (3).html", []byte("mine too"))
	names := make([]string, 3)
	var together sync.WaitGroup
	for index := range names {
		wanted := h.shelved("Report.html", pattern(20, byte(index+1)))
		together.Go(func() { names[index] = h.keep(wanted).Name })
	}
	together.Wait()
	seen := strings.Join(names, " ")
	for _, name := range []string{"Report (2).html", "Report (4).html", "Report (5).html"} {
		if !strings.Contains(seen, name) {
			t.Errorf("the names are %q, and %q is missing", names, name)
		}
	}
}

func TestACopyThatFailsLeavesNothing(t *testing.T) {
	t.Parallel()
	h := newShelf(t)
	full, damaged, lost := h.shelved("a.html", pattern(20, 1)), h.shelved("b.html", pattern(20, 2)), h.shelved("c.html", pattern(20, 3))
	if err := os.WriteFile(filepath.Join(h.directory, damaged.ContentID.String()), pattern(20, 9), 0o600); err != nil {
		t.Fatal(err)
	}
	h.service.Discard(lost.ContentID)
	before, err := os.ReadDir(h.directory)
	if err != nil {
		t.Fatal(err)
	}
	for wanted, problem := range map[*core.Copy]error{&damaged: errNoCopy, &lost: errNoCopy} {
		if _, err := h.service.Keep(t.Context(), *wanted); err == nil || err.Error() != problem.Error() {
			t.Errorf("%s: %v, want %v", wanted.Name, err, problem)
		}
	}
	h.setFree(0)
	if _, err := h.service.Keep(t.Context(), full); err == nil || err.Error() != errNoRoom.Error() {
		t.Errorf("a full disk answered %v", err)
	}
	if after, err := os.ReadDir(h.directory); err != nil || len(after) != len(before) {
		t.Errorf("%d contents became %d, %v", len(before), len(after), err)
	}
}

func TestAFileThatWasSentIsFound(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.callAs(maker)
	older := h.store("app.apk", pattern(30, 1))
	newest := h.store("app.apk", pattern(30, 2))
	h.store("app.apk", pattern(31, 3))
	sender := map[string]any{"key": "folder-of-pages", "name": "pages", "count": 2}
	for index, name := range []string{"one.html", "two.html"} {
		content := pattern(10, byte(index+1))
		upload := h.create(map[string]any{"name": name, "sizeBytes": len(content), "group": sender})
		h.wantAppended(h.append(upload.ID, 0, content), int64(len(content)), "complete")
	}
	for sent, want := range map[core.SentFile][]string{
		{DeviceID: maker, Name: "app.apk", SizeBytes: 30}:    {newest.ID + newest.SHA256, older.ID + older.SHA256},
		{DeviceID: maker, Name: "app.apk", SizeBytes: 32}:    nil,
		{DeviceID: "nOTHER", Name: "app.apk", SizeBytes: 30}: nil,
		{DeviceID: maker, Name: "pages", SizeBytes: 20}:      {"group"},
		{DeviceID: maker, Name: "one.html", SizeBytes: 10}:   nil,
	} {
		found, err := h.service.FindSent(t.Context(), sent)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, one := range found {
			if one.IsGroup {
				got = append(got, "group"+one.SHA256)
			} else {
				got = append(got, one.ID.String()+one.SHA256)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%+v was found as %q, want %q", sent, got, want)
		}
	}
}
