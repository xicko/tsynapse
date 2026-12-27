package send

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	offersPath    = "/file-offers"
	comesWithin   = 10 * time.Second
	silentFor     = 30 * time.Second
	settlesWithin = 2 * time.Minute
	offerLasts    = 5 * time.Minute
	asksSoon      = time.Second
	asksLater     = 5 * time.Second
	asksSeldom    = 30 * time.Second
	lastCall      = 3 * time.Second

	offerClosed = "closed"
	offerTaken  = "taken"
)

var (
	errFetched = errors.New("the phone fetches the file straight")
	errTaken   = errors.New("the phone has the file")
	errRefused = errors.New("the phone does not take the file straight")
)

type waits struct {
	comes, silent, settles, soon, later, seldom time.Duration
}

var usualWaits = waits{comes: comesWithin, silent: silentFor, settles: settlesWithin, soon: asksSoon, later: asksLater, seldom: asksSeldom}

type offer struct {
	ID       string  `json:"id"`
	State    string  `json:"state"`
	Problem  *string `json:"problem"`
	FetchKey string  `json:"fetchKey"`
	ProofKey string  `json:"proofKey"`
}

func (s *Sender) fetchesStraight(ctx context.Context, recipientID string) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if known, isKnown := s.straightPhones[recipientID]; isKnown {
		return known
	}
	var device struct {
		Facts *struct {
			FetchesStraight bool `json:"fetchesStraight"`
		} `json:"facts"`
	}
	if err := s.hub.ask(ctx, http.MethodGet, "/devices/"+recipientID, nil, nil, &device); err != nil {
		return false
	}
	s.straightPhones[recipientID] = device.Facts != nil && device.Facts.FetchesStraight
	return s.straightPhones[recipientID]
}

func (d delivery) toPhone(ctx context.Context) (Way, error) {
	port, err := d.sender.ready.open(ctx)
	if err != nil {
		return "", ctx.Err()
	}
	defer d.sender.ready.leave()
	made, err := d.offer(ctx, port)
	if err != nil {
		return "", ctx.Err()
	}
	if made.State == offerTaken {
		return Earlier, nil
	}
	d.movedStraight(0)
	standing, stop := context.WithCancelCause(ctx)
	file := &readyFile{
		recipientID: d.parcel.Recipient.ID,
		source:      d.source,
		progressed:  d.movedStraight,
		stop:        stop,
		fetchKey:    made.FetchKey,
		proofKey:    made.ProofKey,
	}
	d.sender.ready.put(made.ID, file)
	defer d.sender.ready.remove(made.ID)
	var following sync.WaitGroup
	following.Go(func() { d.follow(standing, stop, made.ID, port, file) })
	way, err := d.untilThere(standing, file)
	stop(nil)
	following.Wait()
	if errors.Is(context.Cause(standing), errTaken) {
		if file.isOnHub {
			d.forget(ctx, uploadsPath+"/"+made.ID)
		}
		return Direct, nil
	}
	d.forget(ctx, offersPath+"/"+made.ID)
	if errors.Is(context.Cause(standing), errRefused) {
		return "", d.source.check()
	}
	return way, err
}

func (d delivery) movedStraight(done int64) {
	d.tell(Progress{Name: d.source.name, Way: Direct, Done: done, Size: d.source.size})
}

func (d delivery) offer(ctx context.Context, port uint16) (offer, error) {
	body := struct {
		RecipientID string `json:"recipientId"`
		Name        string `json:"name"`
		MediaType   string `json:"mediaType"`
		SizeBytes   int64  `json:"sizeBytes"`
		SHA256      string `json:"sha256"`
		Port        uint16 `json:"port"`

		Group *membership `json:"group,omitempty"`
	}{RecipientID: d.parcel.Recipient.ID, Name: d.source.name, MediaType: mediaTypeOf(d.source.name), SizeBytes: d.source.size, SHA256: d.source.sum, Port: port, Group: d.parcel.membership()}
	var made offer
	err := d.sender.hub.ask(ctx, http.MethodPost, offersPath, http.Header{keyHeader: {d.key}}, body, &made)
	return made, err
}

func (d delivery) untilThere(ctx context.Context, file *readyFile) (Way, error) {
	for {
		if err := file.waitUntilQuiet(ctx, d.sender.waits); err != nil {
			return "", err
		}
		if err := d.source.check(); err != nil {
			return "", err
		}
		uploading, stop := context.WithCancelCause(ctx)
		file.interruptWhenItMoves(stop)
		file.isOnHub = true
		way, err := d.throughHub(uploading)
		file.interruptWhenItMoves(nil)
		isFetched := errors.Is(context.Cause(uploading), errFetched)
		stop(nil)
		if err == nil && way == Earlier {
			return Through, nil
		}
		if err == nil || !isFetched {
			return way, err
		}
	}
}

func (d delivery) follow(ctx context.Context, stop context.CancelCauseFunc, id string, port uint16, file *readyFile) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-file.news:
		case <-time.After(file.asksAgainIn(d.sender.waits)):
		}
		var now offer
		err := d.sender.hub.ask(ctx, http.MethodPost, offersPath+"/"+id+"/renewals", nil, nil, &now)
		if err == nil && now.State == offerClosed && now.Problem == nil {
			now, err = d.offer(ctx, port)
		}
		switch {
		case isRefusal(err, http.StatusConflict) || isRefusal(err, http.StatusNotFound) || err == nil && now.Problem != nil:
			stop(errRefused)
		case err != nil:
		case now.State == offerTaken:
			stop(errTaken)
		default:
			file.knows(now)
		}
	}
}

func (d delivery) forget(ctx context.Context, path string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), lastCall)
	defer cancel()
	_ = d.sender.hub.ask(ctx, http.MethodDelete, path, nil, nil, nil)
}

func (f *readyFile) knows(now offer) {
	f.shelf.mutex.Lock()
	defer f.shelf.mutex.Unlock()
	f.fetchKey, f.proofKey, f.confirmedAt = now.FetchKey, now.ProofKey, clock.Now()
}

func (f *readyFile) interruptWhenItMoves(stop context.CancelCauseFunc) {
	f.shelf.mutex.Lock()
	defer f.shelf.mutex.Unlock()
	f.whenMoved = stop
}

func (f *readyFile) asksAgainIn(waits waits) time.Duration {
	f.shelf.mutex.Lock()
	defer f.shelf.mutex.Unlock()
	switch {
	case f.serving > 0:
		return waits.seldom
	case f.reached == f.source.size:
		return waits.soon
	default:
		return waits.later
	}
}

func (f *readyFile) quietIn(waits waits) time.Duration {
	f.shelf.mutex.Lock()
	defer f.shelf.mutex.Unlock()
	movedAt := f.shelf.movedAt[f.recipientID]
	left := waits.comes - clock.AwakeSince(f.offeredAt)
	switch {
	case f.reached == f.source.size:
		left = waits.settles - clock.AwakeSince(movedAt)
	case f.shelf.absent[f.recipientID]:
		left = 0
	case movedAt.After(f.offeredAt):
		left = waits.silent - clock.AwakeSince(movedAt)
	}
	f.shelf.absent[f.recipientID] = f.shelf.absent[f.recipientID] || left <= 0
	return left
}

func (f *readyFile) waitUntilQuiet(ctx context.Context, waits waits) error {
	for {
		left := f.quietIn(waits)
		if left <= 0 {
			return context.Cause(ctx)
		}
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-time.After(left):
		}
	}
}
