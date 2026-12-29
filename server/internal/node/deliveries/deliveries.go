package deliveries

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/applines"
	"github.com/xicko/tsynapse/server/internal/node/files"
	"github.com/xicko/tsynapse/server/internal/node/send"
)

const (
	tellEvery = 100 * time.Millisecond
	stopped   = "it was stopped"
	running   = "it is on its way already"
)

type sender interface {
	SendTelling(ctx context.Context, parcel send.Parcel, report func(send.Progress)) (send.Way, error)
}

type Fetcher interface {
	Fetch(ctx context.Context, order files.Order, tell func(received int64)) files.End
	Forget(request string) files.End
}

type desk struct {
	sender sender
	fetch  func() (Fetcher, error)
	app    *applines.Speaker
	giveUp context.CancelFunc
	logger *slog.Logger

	mutex    sync.Mutex
	stops    map[string]context.CancelFunc
	isClosed bool
	open     sync.WaitGroup
}

func Run(ctx context.Context, sender sender, fetch func() (Fetcher, error), input io.Reader, output io.Writer, logger *slog.Logger) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	d := &desk{
		sender: sender,
		fetch:  fetch,
		app:    applines.NewSpeaker(output),
		giveUp: stop,
		logger: logger,
		stops:  map[string]context.CancelFunc{},
	}
	go func() {
		defer stop()
		applines.Hear(input, logger, func(line said) { d.hear(ctx, line) })
	}()
	<-ctx.Done()
	d.close()
}

func (d *desk) close() {
	d.mutex.Lock()
	d.isClosed = true
	d.mutex.Unlock()
	d.open.Wait()
}

func (d *desk) hear(ctx context.Context, line said) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if stop, isOpen := d.stops[line.Stop]; isOpen {
		stop()
	}
	switch {
	case d.isClosed:
	case line.Begin != nil:
		d.begin(ctx, line.Begin.ID, func(ctx context.Context) ending { return d.deliver(ctx, *line.Begin) })
	case line.Fetch != nil:
		d.begin(ctx, line.Fetch.ID, func(ctx context.Context) ending { return d.download(ctx, *line.Fetch) })
	case line.Forget != nil:
		d.begin(ctx, line.Forget.ID, func(context.Context) ending { return d.forget(line.Forget.Request) })
	}
}

func (d *desk) begin(ctx context.Context, id string, work func(ctx context.Context) ending) {
	if _, isOpen := d.stops[id]; isOpen {
		d.say(endLine{ID: id, Ended: ending{Problem: running}})
		return
	}
	ctx, stop := context.WithCancel(ctx)
	d.stops[id] = stop
	d.open.Go(func() {
		defer stop()
		ended := work(ctx)
		d.mutex.Lock()
		delete(d.stops, id)
		d.mutex.Unlock()
		d.say(endLine{ID: id, Ended: ended})
	})
}

func (d *desk) say(line any) {
	if err := d.app.Say(line); err != nil {
		d.giveUp()
	}
}

func (d *desk) tellerOf(id string) *teller {
	return &teller{say: func(now progress) { d.say(progressLine{ID: id, Progress: now}) }}
}

func (d *desk) download(ctx context.Context, order order) ending {
	fetcher, err := d.fetch()
	if err != nil {
		d.logger.Warn("the folder for downloads cannot be used", "error", err)
		return ending{Fetched: string(files.Shut)}
	}
	teller := d.tellerOf(order.ID)
	end := fetcher.Fetch(ctx, order.files(), func(received int64) {
		teller.tell(send.Progress{Way: send.Through, Done: received, Size: order.SizeBytes})
	})
	if ctx.Err() != nil && end != files.Fetched {
		return ending{Problem: stopped}
	}
	return ending{Fetched: string(end)}
}

func (d *desk) forget(request string) ending {
	fetcher, err := d.fetch()
	if err != nil {
		return ending{Fetched: string(files.Shut)}
	}
	return ending{Fetched: string(fetcher.Forget(request))}
}

func (o order) files() files.Order {
	return files.Order{
		Request:   o.Request,
		FileID:    o.FileID,
		Name:      o.Name,
		SizeBytes: o.SizeBytes,
		SHA256:    o.SHA256,
		Folder:    o.Folder,
		Group:     o.Group,
	}
}

func (d *desk) deliver(ctx context.Context, wish wish) ending {
	teller := d.tellerOf(wish.ID)
	way, err := d.sender.SendTelling(ctx, wish.parcel(), teller.tell)
	if ctx.Err() != nil {
		return ending{Problem: stopped}
	}
	if err != nil {
		reason := send.ReasonOf(err)
		d.logger.Warn("a file of the app did not arrive this way", "reason", reason)
		return ending{Problem: reason}
	}
	return ending{Way: string(way)}
}

func (w wish) parcel() send.Parcel {
	parcel := send.Parcel{
		Path:      w.Path,
		Name:      w.Name,
		Recipient: send.Recipient{ID: w.RecipientID},
		Keep:      time.Duration(w.KeepSeconds) * time.Second,
		Request:   w.Request,
		Folder:    w.Folder,
	}
	if w.Group != nil {
		parcel.Group = &send.Group{Key: w.Group.Key, Name: w.Group.Name, Count: w.Group.Count}
	}
	return parcel
}

type teller struct {
	say func(progress)

	mutex  sync.Mutex
	last   progress
	toldAt time.Time
}

func (t *teller) tell(now send.Progress) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	next := progress{Step: stepOf(now), DoneBytes: now.Done, UploadID: now.UploadID}
	isNews := next.Step != t.last.Step || next.UploadID != t.last.UploadID || now.Done == now.Size
	if !isNews && clock.AwakeSince(t.toldAt) < tellEvery {
		return
	}
	t.last, t.toldAt = next, time.Now()
	t.say(next)
}

func stepOf(now send.Progress) step {
	switch {
	case now.Reading:
		return reading
	case now.Way == send.Direct:
		return straight
	default:
		return through
	}
}
