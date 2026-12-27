package files

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
)

const shelfLimit = 1000

type shelf struct {
	contents core.Contents

	mutex   sync.Mutex
	rows    map[uuid.UUID]core.Received
	next    uuid.UUID
	refusal error
}

type shelfInput struct {
	request huma.Context
}

func (i *shelfInput) Resolve(ctx huma.Context) []error {
	i.request = ctx
	return nil
}

func (s *shelf) Register(api huma.API, _ chi.Router) {
	operation := core.Operation("put-on-shelf", http.MethodPost, "/shelf", "Shelf", "Put a content on the shelf", http.StatusNoContent)
	operation.RequestBody = &huma.RequestBody{Required: true, Content: map[string]*huma.MediaType{chunkType: {}}}
	huma.Register(api, operation, func(ctx context.Context, input *shelfInput) (*struct{}, error) {
		s.mutex.Lock()
		id := s.next
		s.mutex.Unlock()
		return nil, s.contents.Receive(ctx, core.Arriving{ID: id, Request: input.request, AtMost: shelfLimit}, func(_ context.Context, content *os.File, received core.Received) error {
			s.mutex.Lock()
			defer s.mutex.Unlock()
			if read, err := io.ReadAll(content); err != nil || int64(len(read)) != received.SizeBytes {
				return errors.Join(errors.New("the content is not whole"), err)
			}
			if s.refusal == nil {
				s.rows[id] = received
			}
			return s.refusal
		})
	})
}

func (s *shelf) Run(context.Context) error { return nil }

func (s *shelf) ListContents(_ context.Context, after uuid.UUID, limit int64) ([]uuid.UUID, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	var ids []uuid.UUID
	for id := range s.rows {
		if bytes.Compare(id[:], after[:]) > 0 {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(left, right uuid.UUID) int { return bytes.Compare(left[:], right[:]) })
	return ids[:min(int64(len(ids)), limit)], nil
}

func (s *shelf) KnownContents(_ context.Context, ids []uuid.UUID) ([]uuid.UUID, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return slices.DeleteFunc(slices.Clone(ids), func(id uuid.UUID) bool { _, known := s.rows[id]; return !known }), nil
}

func (s *shelf) ForgetContent(_ context.Context, id uuid.UUID) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.rows, id)
	return nil
}

func (s *shelf) holds(id string) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	_, held := s.rows[uuid.MustParse(id)]
	return held
}

func newShelf(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.shelf = &shelf{rows: map[uuid.UUID]core.Received{}}
	h.restart()
	return h
}

func (h *harness) nextOnShelf() string {
	h.t.Helper()
	id := newID(h.t)
	h.shelf.mutex.Lock()
	defer h.shelf.mutex.Unlock()
	h.shelf.next = uuid.MustParse(id)
	return id
}

func (h *harness) shelve(body io.Reader) (string, answer) {
	h.t.Helper()
	id := h.nextOnShelf()
	return id, h.call(http.MethodPost, "/shelf", map[string]string{"Content-Type": chunkType}, body)
}

func (h *harness) wantNothingOf(id string) {
	h.t.Helper()
	h.wantOnDisk(id, false)
	if h.shelf.holds(id) {
		h.t.Fatal("a refused content has a row")
	}
}

func TestContentsOfOthersShareTheFolder(t *testing.T) {
	t.Parallel()
	h := newShelf(t)
	content := pattern(500, 3)
	id, got := h.shelve(bytes.NewReader(content))
	h.want(got, http.StatusNoContent)
	if received := h.shelf.rows[uuid.MustParse(id)]; received.SizeBytes != 500 || hex.EncodeToString(received.SHA256) != hashOf(content) {
		t.Fatalf("received %+v", received)
	}
	h.sweep()
	h.wantOnDisk(id, true)
	opened, err := h.service.Open(t.Context(), uuid.MustParse(id))
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close()
	if read, err := io.ReadAll(opened); err != nil || !bytes.Equal(read, content) {
		t.Fatalf("read %d bytes, %v", len(read), err)
	}
	h.want(h.get("/files/"+id), http.StatusNotFound)
	h.service.Discard(uuid.MustParse(id))
	h.wantOnDisk(id, false)
}

func TestABrokenContentLeavesNothingBehind(t *testing.T) {
	t.Parallel()
	h := newShelf(t)
	id, got := h.shelve(bytes.NewReader(nil))
	h.want(got, http.StatusUnprocessableEntity)
	h.wantNothingOf(id)
	id, got = h.shelve(bytes.NewReader(pattern(shelfLimit+1, 1)))
	h.want(got, http.StatusRequestEntityTooLarge)
	h.wantNothingOf(id)
	id, got = h.shelve(io.MultiReader(bytes.NewReader(pattern(10, 1))))
	h.want(got, http.StatusLengthRequired)
	h.wantNothingOf(id)

	h.shelf.refusal = huma.Error409Conflict("not today")
	id, got = h.shelve(bytes.NewReader(pattern(10, 1)))
	h.want(got, http.StatusConflict)
	h.wantNothingOf(id)
	h.shelf.refusal = nil

	h.setFree(0)
	id, got = h.shelve(bytes.NewReader(pattern(10, 1)))
	h.want(got, http.StatusInsufficientStorage)
	h.wantNothingOf(id)
}

type slowBody struct {
	first   io.Reader
	reached chan struct{}
	goOn    chan struct{}
	last    io.Reader
	once    sync.Once
}

func (b *slowBody) Read(target []byte) (int, error) {
	count, err := b.first.Read(target)
	if !errors.Is(err, io.EOF) {
		return count, err
	}
	b.once.Do(func() { close(b.reached) })
	<-b.goOn
	return b.last.Read(target)
}

func (h *harness) shelveSlowly(size int64, last io.Reader) (id string, body *slowBody, result chan int) {
	h.t.Helper()
	id = h.nextOnShelf()
	body = &slowBody{first: bytes.NewReader(pattern(100, 1)), last: last, reached: make(chan struct{}), goOn: make(chan struct{})}
	result = make(chan int, 1)
	request, err := http.NewRequestWithContext(h.t.Context(), http.MethodPost, h.url+"/shelf", body)
	if err != nil {
		h.t.Fatal(err)
	}
	request.ContentLength = size
	request.Header.Set("Content-Type", chunkType)
	go func() {
		response, err := h.client.Do(request)
		if err != nil {
			result <- 0
			return
		}
		defer response.Body.Close()
		result <- response.StatusCode
	}()
	until.Received(h.t, body.reached)
	return id, body, result
}

func TestAContentThatStillArrivesIsNoOrphan(t *testing.T) {
	t.Parallel()
	h := newShelf(t)
	id, body, result := h.shelveSlowly(200, bytes.NewReader(pattern(100, 2)))
	h.eventuallyWritten(id, 100)
	h.sweep()
	h.wantOnDisk(id, true)
	close(body.goOn)
	if status := until.Received(t, result); status != http.StatusNoContent {
		t.Fatalf("status = %d", status)
	}
	h.sweep()
	h.wantOnDisk(id, true)
}

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, errors.New("the phone went away") }

func TestAContentThatStopsHalfwayIsRemoved(t *testing.T) {
	t.Parallel()
	h := newShelf(t)
	id, body, result := h.shelveSlowly(200, brokenReader{})
	h.eventuallyWritten(id, 100)
	close(body.goOn)
	until.Received(t, result)
	until.True(h.t, "the half content is gone", func() bool {
		_, err := os.Stat(h.path(id))
		return os.IsNotExist(err)
	})
	h.wantNothingOf(id)
}

func TestAContentThatStandsStillIsRemoved(t *testing.T) {
	t.Parallel()
	h := newShelf(t)
	h.service.idle = 50 * time.Millisecond
	id, body, result := h.shelveSlowly(200, bytes.NewReader(pattern(100, 2)))
	defer close(body.goOn)
	if status := until.Received(t, result); status != http.StatusRequestTimeout {
		t.Fatalf("status = %d", status)
	}
	h.wantNothingOf(id)
}

func TestALostContentIsForgottenByItsOwner(t *testing.T) {
	t.Parallel()
	h := newShelf(t)
	kept, _ := h.shelve(bytes.NewReader(pattern(10, 1)))
	lost, _ := h.shelve(bytes.NewReader(pattern(10, 2)))
	if err := os.Remove(h.path(lost)); err != nil {
		t.Fatal(err)
	}
	h.sweep()
	if !h.shelf.holds(kept) || h.shelf.holds(lost) {
		t.Fatal("the owner should forget the lost content and only that")
	}
}

func TestAnotherFolderIsNotTakenWhileOthersHaveContents(t *testing.T) {
	t.Parallel()
	h := newShelf(t)
	id, _ := h.shelve(bytes.NewReader(pattern(10, 1)))
	mount := h.takeDiskAway()
	h.wantForeign()
	if !h.shelf.holds(id) {
		t.Fatal("a content was forgotten while its disk was away")
	}
	refused, got := h.shelve(bytes.NewReader(pattern(10, 1)))
	h.want(got, http.StatusServiceUnavailable)
	h.wantNothingOf(refused)
	mount()
	h.sweep()
	h.wantOnDisk(id, true)
}
