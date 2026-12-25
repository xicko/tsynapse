package push

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/push/store"
)

const (
	iPhone        = "n8"
	fakeDeviceKey = "secretKey23456789ABCDE"
)

type fakeBark struct {
	server   *httptest.Server
	answer   func(sent barkMessage) reply
	mutex    sync.Mutex
	received []barkMessage
	paths    []string
	shown    map[string]barkMessage
}

func newFakeBark(t *testing.T) *fakeBark {
	t.Helper()
	fake := &fakeBark{shown: map[string]barkMessage{}}
	fake.answer = func(sent barkMessage) reply {
		if sent.DeviceKey != fakeDeviceKey {
			return unknownToBark(sent.DeviceKey)
		}
		return reply{status: http.StatusOK, body: `{"code":200,"message":"success","timestamp":1}`}
	}
	fake.server = httptest.NewServer(fake)
	t.Cleanup(fake.server.Close)
	return fake
}

func unknownToBark(key string) reply {
	return reply{status: http.StatusBadRequest, body: `{"code":400,"message":"failed to get device token: failed to get [` + key + `] device token from database","timestamp":1}`}
}

func refusedByApple(reason string) reply {
	return reply{status: http.StatusInternalServerError, body: `{"code":500,"message":"push failed: ` + reason + `","timestamp":1}`}
}

func (f *fakeBark) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	var sent barkMessage
	if err := json.NewDecoder(request.Body).Decode(&sent); err != nil {
		response.WriteHeader(http.StatusBadRequest)
		return
	}
	said := f.answer(sent)
	f.mutex.Lock()
	f.received = append(f.received, sent)
	f.paths = append(f.paths, request.URL.Path)
	switch {
	case said.status != http.StatusOK:
	case sent.Delete == barkDelete:
		delete(f.shown, sent.ID)
	default:
		f.shown[sent.ID] = sent
	}
	f.mutex.Unlock()
	said.write(response)
}

func (f *fakeBark) sent() []barkMessage {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return slices.Clone(f.received)
}

func (f *fakeBark) titles() []string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	titles := []string{}
	for one := range maps.Values(f.shown) {
		titles = append(titles, one.Title)
	}
	slices.Sort(titles)
	return titles
}

func (h *harness) connectBark(t *testing.T) {
	t.Helper()
	saved := store.SavePushTokenParams{DeviceID: iPhone, Provider: providerBark, Token: fakeDeviceKey, Accepts: acceptsNotification, Address: h.bark.server.URL}
	if err := h.saveToken(t.Context(), saved); err != nil {
		t.Fatal(err)
	}
}
