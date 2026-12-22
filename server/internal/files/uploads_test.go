package files

import (
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/httpx"
)

func TestUploadInChunks(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(1000, 1)

	got := h.propose(map[string]any{"name": "photo.jpg", "mediaType": "image/jpeg", "sizeBytes": 1000, "sha256": hashOf(content)})
	h.want(got, http.StatusCreated)
	upload := coretest.Decode[Upload](t, got.body)
	if location := got.header.Get("Location"); location != httpx.BasePath+"/uploads/"+upload.ID {
		t.Fatalf("Location = %q", location)
	}
	if upload.SizeBytes != 1000 || upload.ReceivedBytes != 0 || upload.MaxChunkBytes != maxChunk || !upload.ExpiresAt.Equal(h.clock.Now().Add(24*time.Hour)) {
		t.Fatalf("unexpected upload %+v", upload)
	}

	h.wantAppended(h.append(upload.ID, 0, content[:400]), 400, "incomplete")
	h.wantAppended(h.append(upload.ID, 400, nil), 400, "incomplete")
	if received := h.received(upload.ID); received != 400 {
		t.Fatalf("receivedBytes = %d, want 400", received)
	}
	h.want(h.get("/files/"+upload.ID), http.StatusNotFound)
	h.want(h.get("/files/"+upload.ID+"/content"), http.StatusNotFound)
	h.want(h.remove("/files/"+upload.ID), http.StatusNotFound)
	if listed := coretest.Decode[page](t, h.get("/files").body); len(listed.Items) != 0 {
		t.Fatalf("an unfinished upload is listed: %+v", listed.Items)
	}
	if h.events.count(events.FileCreated, upload.ID) != 0 || len(h.fixture.Push.Sent()) != 0 {
		t.Fatal("an unfinished upload was announced")
	}

	h.wantAppended(h.append(upload.ID, 400, content[400:]), 1000, "complete")
	file := h.file(upload.ID)
	if file.Name != "photo.jpg" || file.MediaType != "image/jpeg" || file.SizeBytes != 1000 || file.SHA256 != hashOf(content) || file.DeviceID != coretest.Caller.DeviceID {
		t.Fatalf("unexpected file %+v", file)
	}
	h.wantContent(upload.ID, content)
	if h.events.count(events.FileCreated, upload.ID) != 1 {
		t.Fatal("the file was not announced once")
	}
	sent := h.fixture.Push.Sent()
	if len(sent) != 1 || sent[0].Title != "New file from laptop" || sent[0].Body != "photo.jpg" || sent[0].ExcludeDeviceID != coretest.Caller.DeviceID || sent[0].Data["fileId"] != upload.ID {
		t.Fatalf("unexpected push messages %+v", sent)
	}
}

func TestLostFinalAnswerCanBeRecovered(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	file := h.store("a.txt", content)

	h.wantOffset(h.append(file.ID, 0, content), http.StatusConflict, 100)
	if received := h.received(file.ID); received != 100 {
		t.Fatalf("receivedBytes = %d, want 100", received)
	}
	h.wantAppended(h.append(file.ID, 100, nil), 100, "complete")
	h.wantOffset(h.append(file.ID, 100, []byte("more")), http.StatusRequestEntityTooLarge, 100)
	h.want(h.remove("/uploads/"+file.ID), http.StatusConflict)
	h.wantContent(file.ID, content)
	if h.events.count(events.FileCreated, file.ID) != 1 {
		t.Fatal("the file was announced again")
	}
}

func TestEmptyFileIsCompleteAtOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	upload := h.create(map[string]any{"name": "empty", "sizeBytes": 0})
	if file := h.file(upload.ID); file.SHA256 != hashOf(nil) || file.SizeBytes != 0 {
		t.Fatalf("unexpected file %+v", file)
	}
	h.wantContent(upload.ID, nil)
	h.wantAppended(h.append(upload.ID, 0, nil), 0, "complete")
	if h.events.count(events.FileCreated, upload.ID) != 1 {
		t.Fatal("the empty file was not announced once")
	}
	h.want(h.propose(map[string]any{"name": "empty", "sizeBytes": 0, "sha256": hashOf([]byte("x"))}), http.StatusUnprocessableEntity)
}

func TestAFileIsKeptFromItsLastByte(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	upload := h.create(map[string]any{"name": "slow", "sizeBytes": 100, "keepSeconds": 3600})
	if want := h.clock.Now().Add(uploadLifetime); !upload.ExpiresAt.Equal(want) {
		t.Fatalf("the unfinished upload expires at %s, want %s", upload.ExpiresAt, want)
	}
	h.wantAppended(h.append(upload.ID, 0, pattern(50, 1)), 50, "incomplete")
	h.clock.advance(3 * time.Hour)
	if err := h.service.expire(t.Context()); err != nil {
		t.Fatal(err)
	}
	h.wantAppended(h.append(upload.ID, 50, pattern(50, 1)), 100, "complete")

	empty := h.create(map[string]any{"name": "empty", "sizeBytes": 0, "keepSeconds": 3600})
	for _, id := range []string{upload.ID, empty.ID} {
		if expiry, want := h.file(id).ExpiresAt, h.clock.Now().Add(time.Hour); expiry == nil || !expiry.Equal(want) {
			t.Fatalf("the finished file expires at %v, want %s", expiry, want)
		}
	}
	h.clock.advance(time.Hour)
	h.want(h.get("/files/"+upload.ID), http.StatusNotFound)
	h.want(h.get("/files/"+empty.ID), http.StatusNotFound)
}

func TestMismatchDiscardsTheUpload(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(500, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 500, "sha256": hashOf(pattern(500, 2))})
	h.wantAppended(h.append(upload.ID, 0, content[:250]), 250, "incomplete")
	h.want(h.append(upload.ID, 250, content[250:]), http.StatusUnprocessableEntity)

	h.want(h.get("/uploads/"+upload.ID), http.StatusNotFound)
	h.want(h.get("/files/"+upload.ID), http.StatusNotFound)
	h.wantOnDisk(upload.ID, false)
	if h.events.count(events.FileCreated, upload.ID) != 0 || len(h.fixture.Push.Sent()) != 0 {
		t.Fatal("a broken upload was announced")
	}
}

func TestCreateRejectsBadInput(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	cases := map[string]map[string]any{
		"no name":            {"sizeBytes": 1},
		"an empty name":      {"name": "", "sizeBytes": 1},
		"a long name":        {"name": strings.Repeat("a", 256), "sizeBytes": 1},
		"a zero byte":        {"name": "a\x00b", "sizeBytes": 1},
		"a negative size":    {"name": "a", "sizeBytes": -1},
		"a huge size":        {"name": "a", "sizeBytes": 68719476737},
		"a short hash":       {"name": "a", "sizeBytes": 1, "sha256": "abc"},
		"an upper case hash": {"name": "a", "sizeBytes": 1, "sha256": strings.Repeat("A", 64)},
		"a bad media type":   {"name": "a", "sizeBytes": 1, "mediaType": "text/\r\nX-Evil: 1"},
		"a past expiry":      {"name": "a", "sizeBytes": 1, "expiresAt": h.clock.Now().Add(-time.Second)},
		"an expiry of now":   {"name": "a", "sizeBytes": 1, "expiresAt": h.clock.Now()},
		"a time of zero":     {"name": "a", "sizeBytes": 1, "keepSeconds": 0},
		"an endless time":    {"name": "a", "sizeBytes": 1, "keepSeconds": 315360001},
		"two expiries":       {"name": "a", "sizeBytes": 1, "keepSeconds": 60, "expiresAt": h.clock.Now().Add(time.Hour)},
		"an unknown field":   {"name": "a", "sizeBytes": 1, "path": "/etc/passwd"},
	}
	for name, fields := range cases {
		if got := h.propose(fields); got.status != http.StatusUnprocessableEntity {
			t.Errorf("%s: status = %d, want 422: %s", name, got.status, got.body)
		}
	}
	if stored := h.storedFiles(); len(stored) != 0 {
		t.Fatalf("refused uploads left %v", stored)
	}
	upload := h.create(map[string]any{"name": strings.Repeat("ö", 255), "sizeBytes": 1, "mediaType": ""})
	h.wantAppended(h.append(upload.ID, 0, []byte("x")), 1, "complete")
	if file := h.file(upload.ID); file.MediaType != defaultMediaType || file.Name != strings.Repeat("ö", 255) {
		t.Fatalf("unexpected file %+v", file)
	}
}

func TestUploadsMustFit(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.setFree(reservedBytes + 1000)
	h.want(h.propose(map[string]any{"name": "too big", "sizeBytes": 1001}), http.StatusInsufficientStorage)

	first := h.create(map[string]any{"name": "first", "sizeBytes": 600})
	h.want(h.propose(map[string]any{"name": "second", "sizeBytes": 401}), http.StatusInsufficientStorage)
	h.create(map[string]any{"name": "third", "sizeBytes": 400})
	h.want(h.remove("/uploads/"+first.ID), http.StatusNoContent)
	h.create(map[string]any{"name": "fourth", "sizeBytes": 600})
	if stored := h.storedFiles(); len(stored) != 2 {
		t.Fatalf("stored %v, want the two accepted uploads", stored)
	}
}

func TestAnIdleUploadHoldsNoSpace(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.setFree(reservedBytes + 1000)
	abandoned := h.create(map[string]any{"name": "abandoned", "sizeBytes": 600})
	active := h.create(map[string]any{"name": "active", "sizeBytes": 400})
	h.clock.advance(reservationLifetime - time.Second)
	h.wantAppended(h.append(active.ID, 0, pattern(100, 1)), 100, "incomplete")
	h.want(h.propose(map[string]any{"name": "early", "sizeBytes": 600}), http.StatusInsufficientStorage)

	h.clock.advance(time.Second)
	h.want(h.propose(map[string]any{"name": "too big", "sizeBytes": 701}), http.StatusInsufficientStorage)
	h.create(map[string]any{"name": "late", "sizeBytes": 700})
	h.wantAppended(h.append(abandoned.ID, 0, pattern(600, 1)), 600, "complete")
}

func TestSimultaneousUploadsCannotShareTheSameSpace(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.setFree(reservedBytes + 1000)
	statuses := make(chan int, 6)
	for range cap(statuses) {
		go func() {
			got, err := h.send(t.Context(), http.MethodPost, "/uploads", map[string]string{"Content-Type": "application/json"}, strings.NewReader(`{"name":"a","sizeBytes":600}`))
			if err != nil {
				t.Error(err)
			}
			statuses <- got.status
		}()
	}
	accepted := 0
	for range cap(statuses) {
		switch status := <-statuses; status {
		case http.StatusCreated:
			accepted++
		case http.StatusInsufficientStorage:
		default:
			t.Errorf("status = %d", status)
		}
	}
	if accepted != 1 {
		t.Fatalf("accepted %d uploads, want 1", accepted)
	}
}

func TestAppendStopsWhenTheDiskFills(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(1000, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000, "sha256": hashOf(content)})
	h.wantAppended(h.append(upload.ID, 0, content[:500]), 500, "incomplete")

	h.setFree(reservedBytes + 499)
	h.wantOffset(h.append(upload.ID, 500, content[500:]), http.StatusInsufficientStorage, 500)
	h.setFree(reservedBytes + 500)
	h.wantAppended(h.append(upload.ID, 500, content[500:]), 1000, "complete")
	h.wantContent(upload.ID, content)
}

func TestFileSpace(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.store("a", pattern(300, 1))
	h.store("b", pattern(200, 1))
	unfinished := h.create(map[string]any{"name": "c", "sizeBytes": 100})
	h.wantAppended(h.append(unfinished.ID, 0, pattern(50, 1)), 50, "incomplete")
	for free, available := range map[int64]int64{
		reservedBytes + 5000: 4950,
		reservedBytes + 50:   0,
		5000:                 0,
	} {
		h.setFree(free)
		got := h.get("/file-space")
		h.want(got, http.StatusOK)
		want := FileSpace{UsedBytes: 500, FreeBytes: free, AvailableBytes: available, TotalBytes: 1 << 41}
		if usage := coretest.Decode[FileSpace](t, got.body); usage != want {
			t.Fatalf("space = %+v, want %+v", usage, want)
		}
	}

	h.setFree(reservedBytes + 5000)
	h.want(h.propose(map[string]any{"name": "too big", "sizeBytes": 4951}), http.StatusInsufficientStorage)
	h.create(map[string]any{"name": "fits", "sizeBytes": 4950})

	measured, err := measureSpace(t.TempDir())
	if err != nil || measured.free <= 0 || measured.total < measured.free {
		t.Fatalf("measureSpace() = %+v, %v", measured, err)
	}
}

type page struct {
	Items      []File `json:"items"`
	NextCursor string `json:"nextCursor"`
}

func TestListFiles(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	names := []string{"Report 100%.pdf", "report_final.pdf", "ΣΊΣΥΦΟΣ.txt", "holiday.jpg"}
	for _, name := range names {
		h.store(name, []byte(name))
	}
	list := func(query string) ([]string, string) {
		got := h.get("/files?" + query)
		h.want(got, http.StatusOK)
		listed := coretest.Decode[page](t, got.body)
		found := []string{}
		for _, file := range listed.Items {
			found = append(found, file.Name)
		}
		return found, listed.NextCursor
	}

	first, cursor := list("limit=3")
	second, last := list("limit=3&cursor=" + cursor)
	slices.Reverse(names)
	if !slices.Equal(append(first, second...), names) || len(first) != 3 || last != "" {
		t.Fatalf("pages are %q and %q with the cursor %q", first, second, last)
	}
	for search, want := range map[string][]string{
		"REPORT":  {"report_final.pdf", "Report 100%.pdf"},
		"%25":     {"Report 100%.pdf"},
		"t_f":     {"report_final.pdf"},
		".*":      {},
		"holiday": {"holiday.jpg"},
	} {
		if found, _ := list("search=" + search); !slices.Equal(found, want) {
			t.Errorf("search %q found %q, want %q", search, found, want)
		}
	}
	h.want(h.get("/files?cursor=!!"), http.StatusBadRequest)
	h.want(h.get("/files?search=%00"), http.StatusUnprocessableEntity)
	h.want(h.get("/files?search=%ff"), http.StatusUnprocessableEntity)
}

func (h *harness) storedFiles() []string {
	h.t.Helper()
	entries, err := os.ReadDir(h.directory)
	if err != nil && !os.IsNotExist(err) {
		h.t.Fatal(err)
	}
	names := []string{}
	for _, entry := range entries {
		if entry.Name() != markerName {
			names = append(names, entry.Name())
		}
	}
	return names
}
