package screen

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type line interface {
	Send(ctx context.Context, value any) error
	Receive(ctx context.Context, value any) error
}

type view struct {
	phone  phone
	line   line
	logger *slog.Logger
	end    context.CancelCauseFunc
	wanted chan nodelink.ScreenQuality
	filled chan struct{}
	pasted clipboard

	mutex     sync.Mutex
	current   *run
	next      *run
	changed   chan struct{}
	fingers   map[uint64][]byte
	gate      gate
	queue     []nodelink.ScreenOutput
	isDark    bool
	isWatched bool
}

func newView(phone phone, line line, logger *slog.Logger) *view {
	return &view{
		phone:     phone,
		line:      line,
		logger:    logger,
		wanted:    make(chan nodelink.ScreenQuality, 1),
		filled:    make(chan struct{}, 1),
		fingers:   map[uint64][]byte{},
		isWatched: true,
	}
}

func (v *view) show(ctx context.Context, quality nodelink.ScreenQuality, isDark bool) error {
	ctx, v.end = context.WithCancelCause(ctx)
	defer v.end(nil)
	first, err := startRun(ctx, v.phone, quality, askWakefulness)
	if err != nil {
		return err
	}
	v.current, v.isDark = first, isDark
	v.gate.window = windowFor(quality.BitRate)
	if isDark {
		_ = first.tell(displayPower(false))
	}
	var working sync.WaitGroup
	defer working.Wait()
	defer v.close()
	working.Go(func() { v.follow(first) })
	working.Go(func() { v.end(v.obey(ctx)) })
	working.Go(func() { v.adjust(ctx, &working) })
	working.Go(func() { v.end(v.deliver(ctx)) })
	<-ctx.Done()
	return context.Cause(ctx)
}

func (v *view) close() {
	v.lift()
	v.pasted.giveBack(v.shown())
	v.mutex.Lock()
	defer v.mutex.Unlock()
	v.current.close(false)
	if v.next != nil {
		v.next.close(false)
	}
}

func (v *view) shown() *run {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	return v.current
}

func (v *view) follow(source *run) {
	for {
		arrived, err := source.next()
		if err != nil {
			v.lose(source, err)
			return
		}
		v.take(source, arrived)
	}
}

func (v *view) lose(lost *run, err error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	switch lost {
	case v.current:
		v.end(errors.Join(errPictureEnds, err))
	case v.next:
		v.next = nil
		lost.close(false)
		close(v.changed)
	}
}

func (v *view) take(source *run, arrived packet) {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	source.remember(arrived)
	isNew := source == v.next && arrived.kind == keyPacket && len(v.fingers) == 0
	if isNew {
		v.changeOver()
		v.introduce()
	} else {
		v.changeOverLate()
	}
	if source == v.current {
		v.pass(arrived)
		v.freshen()
	}
}

func (v *view) pass(arrived packet) {
	wasClosed := v.gate.isClosed
	if v.gate.admits(arrived) {
		v.put(nodelink.ScreenOutput{Packet: arrived.data})
	} else if !wasClosed {
		v.put(nodelink.ScreenOutput{Skipped: true})
	}
}

func (v *view) freshen() {
	if v.isWatched && v.gate.asksForFresh() {
		shown := v.current
		go func() { _ = shown.tell(freshVideo()) }()
	}
}

func (v *view) restart() {
	v.gate.shut()
	v.introduce()
	v.freshen()
}

func (v *view) introduce() {
	for _, known := range []packet{v.current.session, v.current.config} {
		if known.data != nil {
			v.pass(known)
		}
	}
}

func (v *view) put(output nodelink.ScreenOutput) {
	v.queue = append(v.queue, output)
	offer(v.filled, struct{}{})
}

func (v *view) deliver(ctx context.Context) error {
	for {
		for _, output := range v.takeQueue() {
			if err := v.line.Send(ctx, output); err != nil {
				return err
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-v.filled:
		}
	}
}

func (v *view) takeQueue() []nodelink.ScreenOutput {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	queued := v.queue
	v.queue = nil
	return queued
}
