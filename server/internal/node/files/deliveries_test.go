package files

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type fakeHub struct {
	files     map[string][]byte
	waiting   []nodelink.WaitingFile
	delivered []nodelink.FileDelivered
	received  []nodelink.FileReceived
	refuses   error
	mutex     sync.Mutex
	silent    error
	asked     int
	offsets   []int64
	pageSize  int
	answer    func(id string, offset int) *http.Response
}

func (h *fakeHub) fail(err error) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.silent = err
}

func (h *fakeHub) store(id, name string, content []byte) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if h.files == nil {
		h.files = map[string][]byte{}
	}
	h.files[id] = content
	h.waiting = append(h.waiting, nodelink.WaitingFile{
		FileID: id, SenderID: sender, Key: "key-" + id, Name: name, SizeBytes: int64(len(content)), SHA256: hashOf(content),
	})
}

func (h *fakeHub) Call(_ context.Context, method string, parameters, result any) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if method == nodelink.MethodFilesWaiting {
		if h.silent != nil {
			return h.silent
		}
		h.asked++
	}
	switch method {
	case nodelink.MethodFilesWaiting:
		return h.list(parameters, result)
	case nodelink.MethodFilesDelivered:
		report, valid := parameters.(nodelink.FileDelivered)
		if !valid {
			return errors.New("this is not a report")
		}
		h.delivered = append(h.delivered, report)
		if report.Problem == "" {
			h.waiting = slices.DeleteFunc(h.waiting, func(file nodelink.WaitingFile) bool { return file.FileID == report.FileID })
		}
		return nil
	case nodelink.MethodFilesReceived:
		if h.refuses != nil {
			return h.refuses
		}
		report, valid := parameters.(nodelink.FileReceived)
		if !valid {
			return errors.New("this is not a report")
		}
		h.received = append(h.received, report)
		return nil
	default:
		return errors.New("the hub does not know " + method)
	}
}

func (h *fakeHub) list(parameters, result any) error {
	after, valid := parameters.(nodelink.FilesAfter)
	if !valid {
		return errors.New("this does not say after which file")
	}
	items := slices.DeleteFunc(slices.Clone(h.waiting), func(file nodelink.WaitingFile) bool { return file.FileID <= after.FileID })
	page := nodelink.WaitingFiles{Items: items}
	if h.pageSize > 0 && len(items) >= h.pageSize {
		page = nodelink.WaitingFiles{Items: items[:h.pageSize], More: true}
	}
	body, err := json.Marshal(page)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, result)
}

func (h *fakeHub) FileContent(_ context.Context, id string, start int64) (*http.Response, error) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.offsets = append(h.offsets, start)
	offset := int(start)
	if h.answer != nil {
		if response := h.answer(id, offset); response != nil {
			return response, nil
		}
		return nil, errors.New("the hub is away")
	}
	return h.rest(id, offset, len(h.files[id])), nil
}

func (h *fakeHub) rest(id string, offset, end int) *http.Response {
	content, found := h.files[id]
	if !found {
		return respond(http.StatusNotFound, "", http.NoBody)
	}
	return respond(http.StatusPartialContent, fmt.Sprintf("bytes %d-%d/%d", offset, len(content)-1, len(content)), io.NopCloser(bytes.NewReader(content[offset:end])))
}

func respond(status int, contentRange string, body io.ReadCloser) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Range": {contentRange}}, Body: body}
}

func (h *harness) deliveriesFrom(hub *fakeHub) *deliveries {
	return &deliveries{
		puller:    puller{ledger: h.ledger, content: hub, silent: usualPatience.silent, logger: h.logger},
		reception: h.reception,
		announcer: h.announcer,
		setbacks:  map[string]setback{},
	}
}

func (d *deliveries) collectAll(ctx context.Context, hub *fakeHub) {
	for _, own := range newLanes(smallFile) {
		d.collect(ctx, hub, own)
	}
}

func inBubble(t *testing.T, script func(t *testing.T, h *harness, hub *fakeHub)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) { script(t, newHarness(t), &fakeHub{}) })
}

func TestWaitingFilesAreTakenFromTheHub(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		first, second := pattern(700_000, 1), pattern(10, 2)
		hub.store("f1", "../a.txt", first)
		hub.store("f2", "a.txt", second)
		hub.store("f3", "empty.txt", nil)
		collected := h.deliveriesFrom(hub)
		collected.collectAll(t.Context(), hub)
		h.wantNames("_a.txt", "a.txt", "empty.txt")
		h.wantContent("_a.txt", first)
		h.wantContent("a.txt", second)
		if want := []nodelink.FileDelivered{{FileID: "f3"}, {FileID: "f2"}, {FileID: "f1"}}; !slices.Equal(hub.delivered, want) {
			t.Fatalf("delivered = %+v", hub.delivered)
		}
		h.wantSettled()
		if strings.Contains(h.logs.String(), "a.txt") {
			t.Fatalf("the log tells a name: %s", h.logs)
		}
	})
}

func TestADeliveryContinuesWhereItStopped(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		content := pattern(100, 1)
		hub.store("f1", "a.txt", content)
		steps := []*http.Response{
			hub.rest("f1", 0, 40),
			nil,
			respond(http.StatusBadGateway, "", http.NoBody),
			respond(http.StatusOK, "", io.NopCloser(bytes.NewReader(content))),
			respond(http.StatusPartialContent, "bytes 0-99/100", io.NopCloser(bytes.NewReader(content))),
			hub.rest("f1", 40, 70),
			hub.rest("f1", 70, 100),
		}
		hub.answer = func(string, int) *http.Response {
			next := steps[0]
			steps = steps[1:]
			return next
		}
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		h.wantContent("a.txt", content)
		want := []int64{0, 40, 40, 40, 40, 40, 70}
		if !slices.Equal(hub.offsets, want) {
			t.Fatalf("asked for %v, want %v", hub.offsets, want)
		}
	})
}

type silentBody struct {
	first  io.Reader
	closed <-chan struct{}
}

func (b silentBody) Read(target []byte) (int, error) {
	if count, _ := b.first.Read(target); count > 0 {
		return count, nil
	}
	<-b.closed
	return 0, context.Canceled
}

func (b silentBody) Close() error { return nil }

type cancelledSource struct {
	*fakeHub
	stuck bool
}

func (s *cancelledSource) FileContent(ctx context.Context, id string, offset int64) (*http.Response, error) {
	response, err := s.fakeHub.FileContent(ctx, id, offset)
	if err == nil && s.stuck {
		s.stuck = false
		response.Body = silentBody{first: io.LimitReader(response.Body, 40), closed: ctx.Done()}
	}
	return response, err
}

func TestASilentHubIsAskedAgain(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		content := pattern(100, 1)
		hub.store("f1", "a.txt", content)
		collected := h.deliveriesFrom(hub)
		collected.content = &cancelledSource{fakeHub: hub, stuck: true}
		started := time.Now()
		collected.collectAll(t.Context(), hub)
		h.wantContent("a.txt", content)
		if waited := time.Since(started); waited != usualPatience.silent {
			t.Fatalf("waited %v for a silent hub", waited)
		}
	})
}

func TestADeliverySurvivesALostLink(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		content := pattern(100, 1)
		hub.store("f1", "a.txt", content)
		collected := h.deliveriesFrom(hub)
		collected.content = &cancelledSource{fakeHub: hub, stuck: true}
		ctx, lose := context.WithCancel(t.Context())
		time.AfterFunc(time.Second, lose)
		collected.collectAll(ctx, hub)
		if len(hub.delivered) != 0 {
			t.Fatalf("a cut delivery was reported as %+v", hub.delivered)
		}
		collected.collectAll(t.Context(), hub)
		h.wantContent("a.txt", content)
		if want := []int64{0, 40}; !slices.Equal(hub.offsets, want) {
			t.Fatalf("asked for %v, want %v", hub.offsets, want)
		}
	})
}

func TestAnUnfinishedDeliveryEndsWithTheFile(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		hub.store("f1", "a.txt", pattern(100, 1))
		collected := h.deliveriesFrom(hub)
		hub.answer = func(string, int) *http.Response { return nil }
		collected.collectAll(t.Context(), hub)
		if len(hub.delivered) != 0 {
			t.Fatalf("a hub that is away was reported as %+v", hub.delivered)
		}
		if len(hub.offsets) != mostAttempts {
			t.Fatalf("asked %d times", len(hub.offsets))
		}
		hub.answer = nil
		delete(hub.files, "f1")
		collected.collectAll(t.Context(), hub)
		h.wantNames()
		h.wantSettled()
		hub.answer = func(string, int) *http.Response { return hub.rest("f2", 0, 40) }
		hub.waiting = nil
		hub.store("f2", "b.txt", pattern(100, 1))
		collected.content = &cancelledSource{fakeHub: hub, stuck: true}
		ctx, lose := context.WithTimeout(t.Context(), time.Second)
		defer lose()
		collected.collectAll(ctx, hub)
		if len(h.names()) != 1 {
			t.Fatalf("the folder holds %q", h.names())
		}
		hub.waiting = nil
		collected.collectAll(t.Context(), hub)
		h.wantNames()
		h.wantSettled()
	})
}

func TestADeliveryProblemIsToldAndTriedAgain(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		content := pattern(100, 1)
		hub.store("f1", "a.txt", content)
		collected := h.deliveriesFrom(hub)
		h.setFree(reservedBytes)
		collected.collectAll(t.Context(), hub)
		if want := []nodelink.FileDelivered{{FileID: "f1", Problem: errNoRoom.Error()}}; !slices.Equal(hub.delivered, want) {
			t.Fatalf("delivered = %+v, want %+v", hub.delivered, want)
		}
		h.setFree(plentyOfRoom)
		collected.collectAll(t.Context(), hub)
		h.wantContent("a.txt", content)
		if last := hub.delivered[len(hub.delivered)-1]; last.Problem != "" {
			t.Fatalf("the file was reported as %+v", last)
		}
	})
}

func TestADamagedDeliveryIsNotAskedForAgain(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		hub.store("f1", "a.txt", pattern(100, 1))
		hub.files["f1"] = pattern(100, 2)
		collected := h.deliveriesFrom(hub)
		collected.collectAll(t.Context(), hub)
		collected.collectAll(t.Context(), hub)
		if len(hub.offsets) != 1 || len(hub.delivered) != 1 || hub.delivered[0].Problem != errDamaged.Error() {
			t.Fatalf("asked %v and told %+v", hub.offsets, hub.delivered)
		}
		h.wantNames()
		h.wantSettled()
	})
}

func TestFilesThatCannotBeTakenDoNotHoldOthersBack(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		hub.pageSize = 3
		for number := range 7 {
			id := fmt.Sprintf("f%d", number)
			hub.store(id, id, pattern(10, byte(number)))
			if number < 6 {
				hub.files[id] = pattern(10, 99)
			}
		}
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		h.wantNames("f6")
		if hub.asked != 6 {
			t.Fatalf("asked for %d pages, want 3 for each lane", hub.asked)
		}
	})
}

func TestADamagedFileIsFetchedLessAndLessOften(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		content := pattern(100, 1)
		hub.store("f1", "a.txt", content)
		hub.files["f1"] = pattern(100, 2)
		collected := h.deliveriesFrom(hub)
		collect := func(downloads int) {
			t.Helper()
			for range 5 {
				collected.collectAll(t.Context(), hub)
			}
			if len(hub.offsets) != downloads {
				t.Fatalf("downloaded %d times, want %d", len(hub.offsets), downloads)
			}
		}
		collect(1)
		if want := []nodelink.FileDelivered{{FileID: "f1", Problem: errDamaged.Error()}}; !slices.Equal(hub.delivered, want) {
			t.Fatalf("delivered = %+v, want %+v", hub.delivered, want)
		}
		until.StillAfter(shortestSetback)
		collect(2)
		until.StillAfter(shortestSetback)
		collect(2)
		until.StillAfter(shortestSetback)
		collect(3)
		for range 20 {
			until.StillAfter(longestSetback)
			collect(len(hub.offsets) + 1)
		}
		hub.files["f1"] = content
		until.StillAfter(longestSetback)
		collect(len(hub.offsets) + 1)
		h.wantContent("a.txt", content)
		if len(collected.setbacks) != 0 {
			t.Fatalf("still remembers %v", collected.setbacks)
		}
	})
}

func TestAFileThatGotNoNameIsNotDownloadedAgain(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		content := pattern(100, 1)
		hub.store("f1", "a.txt", content)
		hub.answer = func(string, int) *http.Response {
			h.allowNewFiles(false)
			return hub.rest("f1", 0, 100)
		}
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		if want := []nodelink.FileDelivered{{FileID: "f1", Problem: errStorage.Error()}}; !slices.Equal(hub.delivered, want) {
			t.Fatalf("delivered = %+v, want %+v", hub.delivered, want)
		}
		h.allowNewFiles(true)
		h.wantAside(1)
		h.stop()

		again := h.startAgain()
		again.deliveriesFrom(hub).collectAll(t.Context(), hub)
		again.wantNames("a.txt")
		again.wantContent("a.txt", content)
		again.wantSettled()
		if len(hub.offsets) != 1 {
			t.Fatalf("downloaded %d times, want once", len(hub.offsets))
		}
	})
}

func TestAHubThatSendsTooMuchCannotFillTheDisk(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		content := pattern(100, 1)
		hub.store("f1", "a.txt", content)
		endless := &countingReader{}
		hub.answer = func(string, int) *http.Response {
			body := io.MultiReader(bytes.NewReader(content), io.LimitReader(endless, 1<<24))
			return respond(http.StatusPartialContent, "bytes 0-99/100", io.NopCloser(body))
		}
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		h.wantContent("a.txt", content)
		if endless.count != 0 {
			t.Fatalf("read %d bytes more than announced", endless.count)
		}
	})
}

type countingReader struct{ count int }

func (r *countingReader) Read(target []byte) (int, error) {
	r.count += len(target)
	return len(target), nil
}

func TestALostReportDoesNotStoreAFileTwice(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		hub.store("f1", "a.txt", pattern(100, 1))
		waiting := slices.Clone(hub.waiting)
		collected := h.deliveriesFrom(hub)
		collected.collectAll(t.Context(), hub)
		hub.waiting = waiting
		collected.collectAll(t.Context(), hub)
		h.wantNames("a.txt")
		if len(hub.delivered) != 2 || len(hub.offsets) != 1 {
			t.Fatalf("asked %v and told %+v", hub.offsets, hub.delivered)
		}
	})
}

func TestAFileThatCameDirectlyIsNotTakenFromTheHubToo(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	hub := &fakeHub{}
	arrived, halfway := pattern(100, 1), pattern(100, 2)
	hub.store("f1", "a.txt", arrived)
	hub.store("f2", "b.txt", halfway)
	for _, file := range slices.Clone(hub.waiting) {
		sent := h.introduce(nodelink.FileExpect{
			SenderID: sender, Key: file.Key, Name: file.Name, SizeBytes: file.SizeBytes, SHA256: file.SHA256, Address: here,
		})
		length := 100
		if file.FileID == "f2" {
			length = 40
		}
		sent.want(sent.append(0, hub.files[file.FileID][:length]), http.StatusNoContent)
	}
	h.deliveriesFrom(hub).collectAll(t.Context(), hub)
	h.wantNames("a.txt", "b.txt")
	h.wantContent("b.txt", halfway)
	h.wantSettled()
	if want := []int64{40}; !slices.Equal(hub.offsets, want) {
		t.Fatalf("asked for %v, want only the rest of the second file", hub.offsets)
	}
	if want := []nodelink.FileDelivered{{FileID: "f1"}, {FileID: "f2"}}; !slices.Equal(hub.delivered, want) {
		t.Fatalf("delivered = %+v", hub.delivered)
	}
	if h.isOpen() {
		t.Fatal("the computer still listens for a file that came through the hub")
	}
}
