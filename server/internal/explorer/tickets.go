package explorer

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httperror"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	mostOfOneDevice = 16
	quietFor        = 30 * time.Second
)

var errTooManyOpen = core.Problem(http.StatusConflict, kindOf(nodelink.CodeExplorerBusy), "Too many files of this device are open at once")

type delivery struct {
	deviceID string
	readerID string
	length   int64
	arrived  chan io.Reader
	done     chan struct{}
	finish   func()
}

type tickets struct {
	mutex   sync.Mutex
	waiting map[string]*delivery
	relayed map[string]*delivery
	open    map[string]int
}

func newTickets() *tickets {
	return &tickets{waiting: map[string]*delivery{}, relayed: map[string]*delivery{}, open: map[string]int{}}
}

func (t *tickets) issue(deviceID string, length int64) (ticket string, wanted *delivery, err error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.open[deviceID] >= mostOfOneDevice {
		return "", nil, errTooManyOpen
	}
	t.open[deviceID]++
	ticket = rand.Text()
	wanted = &delivery{deviceID: deviceID, length: length, arrived: make(chan io.Reader), done: make(chan struct{})}
	wanted.finish = sync.OnceFunc(func() {
		close(wanted.done)
		t.mutex.Lock()
		defer t.mutex.Unlock()
		delete(t.waiting, ticket)
		delete(t.relayed, ticket)
		if t.open[deviceID]--; t.open[deviceID] == 0 {
			delete(t.open, deviceID)
		}
	})
	t.waiting[ticket] = wanted
	return ticket, wanted, nil
}

func (t *tickets) relay(senderID, readerID string, length int64) (ticket string, err error) {
	ticket, wanted, err := t.issue(senderID, length)
	if err != nil {
		return "", err
	}
	t.mutex.Lock()
	defer t.mutex.Unlock()
	wanted.readerID = readerID
	t.relayed[ticket] = wanted
	time.AfterFunc(relayLasts, wanted.finish)
	return ticket, nil
}

func (t *tickets) giveUp(ticket, senderID string) {
	t.mutex.Lock()
	wanted := t.relayed[ticket]
	t.mutex.Unlock()
	if wanted != nil && wanted.deviceID == senderID {
		wanted.finish()
	}
}

func (t *tickets) collect(ticket, readerID string) (*delivery, bool) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	wanted, isKnown := t.relayed[ticket]
	if !isKnown || wanted.readerID != readerID {
		return nil, false
	}
	delete(t.relayed, ticket)
	return wanted, true
}

func (t *tickets) redeem(ticket, deviceID string, length int64) (*delivery, bool) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	wanted, isKnown := t.waiting[ticket]
	if !isKnown || wanted.deviceID != deviceID || wanted.length != length {
		return nil, false
	}
	delete(t.waiting, ticket)
	return wanted, true
}

func (d *delivery) wait(ctx context.Context) (io.Reader, error) {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	select {
	case content := <-d.arrived:
		return content, nil
	case <-ctx.Done():
		return nil, core.Problem(http.StatusGatewayTimeout, kindOf(nodelink.CodeExplorerUnreachable), "The device did not send the file in time")
	}
}

func (s *Service) takeContent(response http.ResponseWriter, request *http.Request) {
	caller, _ := identity.FromContext(request.Context())
	wanted, isKnown := s.tickets.redeem(chi.URLParam(request, "ticket"), caller.DeviceID, request.ContentLength)
	if !isKnown {
		httperror.WriteFor(response, request, http.StatusNotFound, "nobody waits for this file")
		return
	}
	control := http.NewResponseController(response)
	content := patientReader{source: request.Body, limit: control.SetReadDeadline}
	select {
	case wanted.arrived <- content:
	case <-wanted.done:
	case <-request.Context().Done():
		return
	}
	<-wanted.done
	_ = control.SetReadDeadline(time.Now().Add(quietFor))
	response.WriteHeader(http.StatusNoContent)
}

type patientReader struct {
	source io.Reader
	limit  func(time.Time) error
}

func (r patientReader) Read(target []byte) (int, error) {
	if err := r.limit(time.Now().Add(quietFor)); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return 0, err
	}
	return r.source.Read(target)
}
