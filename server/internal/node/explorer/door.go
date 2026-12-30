package explorer

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/straight"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	visitPath     = "/api/v1/explorer/visits"
	doorLasts     = 2 * time.Minute
	silence       = 30 * time.Second
	longestVisit  = 64 << 10
	visitType     = "application/x-tsynapse-visit"
	refusedStatus = http.StatusUnprocessableEntity
)

type tailnet interface {
	straight.Tailnet
	HasAddress(ctx context.Context, address netip.Addr) (bool, error)
}

type doorway struct {
	tailnet tailnet
	port    uint16
	logger  *slog.Logger
	handler http.Handler

	mutex   sync.Mutex
	door    *straight.Door
	closing *time.Timer
	running sync.WaitGroup
}

func (d *doorway) open(ctx context.Context, address netip.Addr) (uint16, error) {
	isOwn, err := d.tailnet.HasAddress(ctx, address)
	if err != nil {
		return 0, err
	}
	if !isOwn {
		return 0, errSilentThere
	}
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if d.door != nil && d.door.Address.Addr() != address {
		d.shut()
	}
	if d.door == nil {
		opened, err := straight.Open(ctx, netip.AddrPortFrom(address, d.port), d.handler, d.logger)
		if err != nil && d.port != 0 {
			opened, err = straight.Open(ctx, netip.AddrPortFrom(address, 0), d.handler, d.logger)
		}
		if err != nil {
			return 0, errors.Join(errSilentThere, err)
		}
		d.door = opened
		d.closing = time.AfterFunc(doorLasts, d.close)
	}
	d.closing.Reset(doorLasts)
	return d.door.Address.Port(), nil
}

func (d *doorway) isUsed() {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if d.closing != nil {
		d.closing.Reset(doorLasts)
	}
}

func (d *doorway) shut() {
	if d.door == nil {
		return
	}
	d.closing.Stop()
	d.running.Go(d.door.Close())
	d.door, d.closing = nil, nil
}

func (d *doorway) close() {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.shut()
}

func (e *Executor) openDoor(ctx context.Context, asked nodelink.ExplorerDoor) (any, error) {
	known, err := e.guests.find(asked.Guest, asked.SenderID)
	if err != nil {
		return nil, err
	}
	port, err := e.doorway.open(ctx, asked.Address)
	if err != nil {
		return nil, explained(err)
	}
	senderKey, receiverKey := e.guests.giveKeys(known)
	return nodelink.ExplorerOpenDoor{Port: port, SenderKey: senderKey, ReceiverKey: receiverKey}, nil
}

func (e *Executor) newDoorway(known tailnet) *doorway {
	made := &doorway{tailnet: known, port: e.settings.ReceivePort, logger: e.logger}
	routes := http.NewServeMux()
	routes.HandleFunc("POST "+visitPath, straight.Known(known, e.logger, e.visitStraight))
	made.handler = routes
	return made
}

func (e *Executor) visitStraight(response http.ResponseWriter, request *http.Request, caller straight.Caller) {
	id, receiverKey, isKnown := e.guests.withKey(caller.DeviceID, caller.Key)
	if !isKnown {
		straight.Refuse(response, http.StatusNotFound, "nothing waits here for this request")
		return
	}
	e.doorway.isUsed()
	defer e.doorway.isUsed()
	response.Header().Set(straight.Proof, receiverKey)
	response.Header().Set("Cache-Control", "no-store")
	response.Header().Set("Content-Type", "application/json")
	control := http.NewResponseController(response)
	arriving := &quickly{ctx: request.Context(), from: request.Body, limit: control.SetReadDeadline}
	body := bufio.NewReaderSize(arriving, longestVisit)
	var asked nodelink.ExplorerVisit
	line, err := body.ReadSlice('\n')
	if err != nil || json.Unmarshal(line, &asked) != nil {
		straight.Refuse(response, http.StatusBadRequest, "the request cannot be read")
		return
	}
	asked.Guest, asked.SenderID = id, caller.DeviceID
	seen, err := e.visit(request.Context(), asked, func(ctx context.Context) (io.ReadCloser, error) {
		arriving.ctx = ctx
		return heeding{Reader: body, stop: context.AfterFunc(ctx, func() { _ = control.SetReadDeadline(time.Now()) })}, nil
	})
	if refused, isRefused := errors.AsType[*nodelink.Error](explained(err)); isRefused {
		response.Header().Set("Connection", "close")
		response.WriteHeader(refusedStatus)
		_ = json.NewEncoder(response).Encode(refused)
		return
	}
	_ = json.NewEncoder(response).Encode(seen)
}

type heeding struct {
	io.Reader

	stop func() bool
}

func (h heeding) Close() error {
	h.stop()
	return nil
}

type quickly struct {
	ctx   context.Context
	from  io.Reader
	limit func(time.Time) error
}

func (q *quickly) Read(into []byte) (int, error) {
	if err := q.limit(time.Now().Add(silence)); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return 0, err
	}
	if err := q.ctx.Err(); err != nil {
		return 0, err
	}
	return q.from.Read(into)
}
