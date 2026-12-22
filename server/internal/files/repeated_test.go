package files

import (
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
)

const requestKey = "request-1"

func (h *harness) createWith(key string, fields map[string]any) Upload {
	h.t.Helper()
	got := h.proposeWith(key, fields)
	h.want(got, http.StatusCreated)
	return coretest.Decode[Upload](h.t, got.body)
}

func TestARepeatedRequestStartsOneUpload(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.setFree(reservedBytes + 1000)
	content := pattern(600, 1)
	fields := map[string]any{"name": "a", "sizeBytes": 600, "sha256": hashOf(content)}
	first := h.createWith(requestKey, fields)
	h.wantAppended(h.append(first.ID, 0, content[:200]), 200, "incomplete")
	if again := h.createWith(requestKey, fields); again.ID != first.ID || again.ReceivedBytes != 200 {
		t.Fatalf("the repeated request answered %+v, want the upload %s at 200", again, first.ID)
	}
	h.wantAppended(h.append(first.ID, 200, content[200:]), 600, "complete")
	if again := h.createWith(requestKey, fields); again.ID != first.ID || again.ReceivedBytes != 600 {
		t.Fatalf("the repeated request answered %+v, want the finished upload %s", again, first.ID)
	}

	h.want(h.remove("/files/"+first.ID), http.StatusNoContent)
	if anew := h.createWith(requestKey, fields); anew.ID == first.ID || anew.ReceivedBytes != 0 {
		t.Fatalf("a request after the file was deleted answered %+v", anew)
	}
}

func TestARepeatedEmptyFileIsAnnouncedOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fields := map[string]any{"name": "empty", "sizeBytes": 0}
	first := h.createWith(requestKey, fields)
	if again := h.createWith(requestKey, fields); again.ID != first.ID {
		t.Fatalf("the repeated request made %s next to %s", again.ID, first.ID)
	}
	if h.events.count(events.FileCreated, first.ID) != 1 || len(h.fixture.Push.Sent()) != 1 {
		t.Fatal("the empty file was not announced once")
	}
}

func TestAKeyBelongsToOneDeviceAndOneUpload(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fields := map[string]any{"name": "a", "sizeBytes": 10, "sha256": hashOf(pattern(10, 1))}
	first := h.createWith(requestKey, fields)
	for name, change := range map[string]map[string]any{
		"another size": {"name": "a", "sizeBytes": 11},
		"another hash": {"name": "a", "sizeBytes": 10, "sha256": hashOf(pattern(10, 2))},
	} {
		if got := h.proposeWith(requestKey, change); got.status != http.StatusConflict {
			t.Errorf("%s: status = %d, want 409: %s", name, got.status, got.body)
		}
	}
	h.execute("UPDATE files SET device_id = 'another-device' WHERE id = $1", first.ID)
	second := h.createWith(requestKey, fields)
	if second.ID == first.ID {
		t.Fatal("a device got the upload of another one")
	}
	h.clock.advance(uploadLifetime)
	if third := h.createWith(requestKey, fields); third.ID == second.ID {
		t.Fatal("the answer names an upload that is already discarded")
	}
	for _, key := range []string{"1234567", "request 1", "request/1"} {
		h.want(h.proposeWith(key, fields), http.StatusUnprocessableEntity)
	}
}
