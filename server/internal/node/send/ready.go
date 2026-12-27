package send

import (
	"context"
	"crypto/subtle"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"strconv"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/straight"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	contentPath = "GET /api/v1/files/{fileId}/content"
	mostRepeats = 3
)

var (
	errNoAddress = errors.New("this computer has no address on the tailnet")
	errReplaced  = errors.New("a newer request took over")
	past         = time.Unix(1, 0)
)

type tailnet interface {
	straight.Tailnet
	Addresses(ctx context.Context) ([]netip.Addr, error)
}

type readyFiles struct {
	tailnet tailnet
	port    uint16
	logger  *slog.Logger
	silence time.Duration

	mutex   sync.Mutex
	door    *straight.Door
	users   int
	files   map[string]*readyFile
	movedAt map[string]time.Time
	absent  map[string]bool
}

type readyFile struct {
	shelf       *readyFiles
	recipientID string
	source      *source
	progressed  func(done int64)
	stop        context.CancelCauseFunc
	news        chan struct{}

	fetchKey    string
	proofKey    string
	offeredAt   time.Time
	confirmedAt time.Time
	interrupt   context.CancelCauseFunc
	serving     int
	reached     int64
	furthest    int64
	repeats     int
	whenMoved   context.CancelCauseFunc
	isOnHub     bool
}

func newReadyFiles(tailnet tailnet, port uint16, logger *slog.Logger) *readyFiles {
	return &readyFiles{
		tailnet: tailnet, port: port, logger: logger, silence: silentFor,
		files: map[string]*readyFile{}, movedAt: map[string]time.Time{}, absent: map[string]bool{},
	}
}

func (r *readyFiles) open(ctx context.Context) (uint16, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.door == nil {
		address, err := r.ownAddress(ctx)
		if err != nil {
			return 0, err
		}
		if r.door, err = r.listen(ctx, address); err != nil {
			return 0, err
		}
	}
	r.users++
	return r.door.Address.Port(), nil
}

func (r *readyFiles) ownAddress(ctx context.Context) (netip.Addr, error) {
	own, err := r.tailnet.Addresses(ctx)
	if err != nil {
		return netip.Addr{}, err
	}
	for _, address := range own {
		if address.Is4() {
			return address, nil
		}
	}
	if len(own) == 0 {
		return netip.Addr{}, errNoAddress
	}
	return own[0], nil
}

func (r *readyFiles) listen(ctx context.Context, address netip.Addr) (*straight.Door, error) {
	routes := http.NewServeMux()
	routes.HandleFunc(contentPath, straight.Known(r.tailnet, r.logger, r.handOut))
	door, err := straight.Open(ctx, netip.AddrPortFrom(address, r.port), routes, r.logger)
	if err != nil && r.port != 0 {
		return straight.Open(ctx, netip.AddrPortFrom(address, 0), routes, r.logger)
	}
	return door, err
}

func (r *readyFiles) leave() {
	r.mutex.Lock()
	r.users--
	var wait func()
	if r.users == 0 {
		wait = r.door.Close()
		r.door = nil
	}
	r.mutex.Unlock()
	if wait != nil {
		wait()
	}
}

func (r *readyFiles) put(id string, file *readyFile) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	file.shelf, file.offeredAt, file.confirmedAt, file.news = r, time.Now(), clock.Now(), make(chan struct{}, 1)
	r.files[id] = file
}

func (r *readyFiles) remove(id string) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if file := r.files[id]; file != nil && file.interrupt != nil {
		file.interrupt(errReplaced)
	}
	delete(r.files, id)
}

func (r *readyFiles) handOut(response http.ResponseWriter, request *http.Request, caller straight.Caller) {
	visit, found := r.begin(request.Context(), request.PathValue("fileId"), caller)
	if !found {
		straight.Refuse(response, http.StatusNotFound, "no such file is kept ready here")
		return
	}
	defer r.end(visit)
	file := visit.file
	controller := http.NewResponseController(response)
	defer context.AfterFunc(visit.ctx, func() { _ = controller.SetWriteDeadline(past) })()
	header := response.Header()
	header.Set(straight.Proof, visit.proofKey)
	header.Set("Content-Type", usualMedia)
	header.Set("Cache-Control", "no-store")
	header.Set("Connection", "close")
	header.Set("ETag", strconv.Quote(file.source.sum))
	if err := file.source.check(); err != nil {
		straight.Refuse(response, http.StatusConflict, ErrChanged.Error())
		_ = controller.Flush()
		file.stop(err)
		return
	}
	http.ServeContent(response, request, "", time.Time{}, &handedOut{
		ReadSeeker: io.NewSectionReader(file.source.file, 0, file.source.size), visit: visit, controller: controller,
	})
}

type visit struct {
	ctx      context.Context
	leave    context.CancelCauseFunc
	file     *readyFile
	proofKey string
}

func (r *readyFiles) begin(ctx context.Context, id string, caller straight.Caller) (visit, bool) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	file := r.files[id]
	if file == nil || file.recipientID != caller.DeviceID || subtle.ConstantTimeCompare([]byte(file.fetchKey), []byte(caller.Key)) != 1 {
		return visit{}, false
	}
	if clock.Since(file.confirmedAt) >= offerLasts {
		return visit{}, false
	}
	if file.interrupt != nil {
		file.interrupt(errReplaced)
	}
	ctx, leave := context.WithCancelCause(ctx)
	file.interrupt = leave
	file.serving++
	return visit{ctx: ctx, leave: leave, file: file, proofKey: file.proofKey}, true
}

func (r *readyFiles) end(ended visit) {
	ended.leave(nil)
	r.mutex.Lock()
	defer r.mutex.Unlock()
	ended.file.serving--
	ended.file.ring()
}

type handedOut struct {
	io.ReadSeeker
	visit      visit
	controller *http.ResponseController
	position   int64
	hasBegun   bool
}

func (h *handedOut) Seek(offset int64, whence int) (int64, error) {
	position, err := h.ReadSeeker.Seek(offset, whence)
	h.position = position
	return position, err
}

func (h *handedOut) Read(target []byte) (int, error) {
	if err := h.visit.ctx.Err(); err != nil {
		return 0, err
	}
	_ = h.controller.SetWriteDeadline(time.Now().Add(h.visit.file.shelf.silence))
	if h.hasBegun {
		h.visit.file.handed(h.position)
	} else {
		h.visit.file.beginsAt(h.position)
	}
	h.hasBegun = true
	count, err := h.ReadSeeker.Read(target)
	h.position += int64(count)
	if h.position == h.visit.file.source.size {
		h.visit.file.handed(h.position)
	}
	return count, err
}

func (f *readyFile) beginsAt(position int64) {
	f.shelf.mutex.Lock()
	defer f.shelf.mutex.Unlock()
	if position < f.furthest {
		f.repeats++
	}
}

func (f *readyFile) handed(reached int64) {
	f.shelf.mutex.Lock()
	if reached > f.furthest {
		f.furthest, f.repeats = reached, 0
	}
	if f.repeats > mostRepeats {
		f.shelf.mutex.Unlock()
		return
	}
	f.reached = reached
	f.shelf.movedAt[f.recipientID], f.shelf.absent[f.recipientID] = time.Now(), false
	for _, other := range f.shelf.files {
		if other.recipientID == f.recipientID && other.whenMoved != nil {
			other.whenMoved(errFetched)
		}
	}
	f.shelf.mutex.Unlock()
	f.progressed(reached)
}

func (f *readyFile) ring() {
	poke.Send(f.news)
}
