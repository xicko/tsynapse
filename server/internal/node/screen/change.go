package screen

import (
	"context"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const relightTime = 700 * time.Millisecond

func (v *view) adjust(ctx context.Context, working *sync.WaitGroup) {
	for {
		select {
		case <-ctx.Done():
			return
		case wanted := <-v.wanted:
			if err := v.change(ctx, wanted, working); err != nil && ctx.Err() == nil {
				v.logger.Warn("change how the screen of a phone is shown", "error", err)
			}
		}
	}
}

func (v *view) change(ctx context.Context, wanted nodelink.ScreenQuality, working *sync.WaitGroup) error {
	shown := v.shown()
	if shown.quality == wanted {
		return nil
	}
	wakefulness := assumeAwake
	if shown.wasAsleep() {
		wakefulness = assumeAsleep
	}
	next, err := startRun(ctx, v.phone, wanted, wakefulness)
	if err != nil {
		return err
	}
	changed := make(chan struct{})
	if !v.expect(ctx, next, changed) {
		next.close(false)
		return ctx.Err()
	}
	working.Go(func() { v.follow(next) })
	select {
	case <-ctx.Done():
	case <-changed:
	}
	return nil
}

func (v *view) expect(ctx context.Context, next *run, changed chan struct{}) bool {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	if ctx.Err() != nil {
		return false
	}
	v.next, v.changed = next, changed
	return true
}

func (v *view) changeOver() {
	old := v.current
	v.current, v.next = v.next, nil
	v.gate.window = windowFor(v.current.quality.BitRate)
	close(v.changed)
	go old.close(true)
	if v.isDark {
		time.AfterFunc(relightTime, v.darkenAgain)
	}
}

func (v *view) changeOverLate() {
	if v.next == nil || !v.next.hasPicture() || len(v.fingers) > 0 {
		return
	}
	v.changeOver()
	v.restart()
}

func (v *view) darkenAgain() {
	v.mutex.Lock()
	shown, isDark := v.current, v.isDark
	v.mutex.Unlock()
	if isDark {
		_ = shown.tell(displayPower(false))
	}
}
