package screen

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (v *view) obey(ctx context.Context) error {
	for {
		var input nodelink.ScreenInput
		if err := v.line.Receive(ctx, &input); err != nil {
			return err
		}
		if input.Watched != nil {
			v.watch(*input.Watched)
		}
		v.account(input)
		if input.Quality != nil && input.Quality.Valid() {
			drain(v.wanted)
			offer(v.wanted, *input.Quality)
		}
		if input.Dark != nil {
			v.darken(*input.Dark)
		}
		if len(input.Control) > 0 {
			v.control(input.Control)
		}
	}
}

func (v *view) account(input nodelink.ScreenInput) {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	v.gate.release(input.Acknowledged)
	if input.Again {
		v.restart()
		return
	}
	v.freshen()
}

func (v *view) watch(isWatched bool) {
	v.turn(isWatched)
	if !isWatched {
		v.lift()
	}
}

func (v *view) turn(isWatched bool) {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	v.isWatched = isWatched
	v.queue = nil
	v.gate.underway = 0
	if isWatched {
		v.restart()
	} else {
		v.gate.shut()
	}
}

func (v *view) darken(isDark bool) {
	v.mutex.Lock()
	v.isDark = isDark
	shown := v.current
	v.mutex.Unlock()
	_ = shown.tell(displayPower(!isDark))
}

func (v *view) control(message []byte) {
	kind, isValid := checkControl(message)
	if !isValid {
		return
	}
	shown, message := v.aim(kind, message)
	switch {
	case kind != controlSetClipboard:
		_ = shown.tell(message)
	case isPaste(message):
		v.pasted.paste(shown, message, func() { v.pasted.giveBack(v.shown()) })
	default:
		v.pasted.forget()
		_ = shown.tell(withoutAnswer(message))
	}
	if kind == controlTouch {
		v.settle()
	}
}

func (v *view) aim(kind controlKind, message []byte) (*run, []byte) {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	if position := positionIn(kind); position > 0 && v.current.session.data != nil {
		message = fitTo(v.current.session.size(), message, position)
	}
	if kind == controlTouch {
		switch pointer, action := fingerOf(message); action {
		case touchUp, touchCancel:
			delete(v.fingers, pointer)
		default:
			v.fingers[pointer] = message
		}
	}
	return v.current, message
}

func (v *view) settle() {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	v.changeOverLate()
}

func (v *view) lift() {
	v.mutex.Lock()
	shown, fingers := v.current, v.fingers
	v.fingers = map[uint64][]byte{}
	v.mutex.Unlock()
	for _, touch := range fingers {
		_ = shown.tell(lifted(touch))
	}
}
