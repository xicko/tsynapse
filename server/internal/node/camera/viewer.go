package camera

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const mostBroken = 60

type line interface {
	Send(ctx context.Context, value any) error
	Receive(ctx context.Context, value any) error
}

type looker struct {
	Login    string `json:"login"`
	Device   string `json:"device"`
	Language string `json:"-"`
}

type viewer struct {
	looker   looker
	cameraID string
	line     line
	end      context.CancelCauseFunc
	life     context.Context
	frames   chan frame
	skipped  chan struct{}

	mutex sync.Mutex
	gate  gate
}

func newViewer(ctx context.Context, request nodelink.CameraOpen, line line) *viewer {
	life, end := context.WithCancelCause(ctx)
	return &viewer{
		looker:   looker{Login: request.Login, Device: request.Device, Language: request.Language},
		cameraID: request.CameraID,
		line:     line,
		end:      end,
		life:     life,
		frames:   make(chan frame, 1),
		skipped:  make(chan struct{}, 1),
		gate:     gate{quality: request.Quality},
	}
}

func (v *viewer) stop(why nodelink.CameraEnd) {
	v.end(endedAs(why, nil))
}

func (v *viewer) wish() wish {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	return wish{side: v.gate.quality.LongestSide, frames: v.gate.quality.FramesPerSecond}
}

func (v *viewer) wants(now time.Time) bool {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	isWanted, isSkipped := v.gate.admits(now)
	if isSkipped {
		poke.Send(v.skipped)
	}
	return isWanted
}

func (v *viewer) take(taken frame) {
	select {
	case v.frames <- taken:
	case <-v.life.Done():
	}
}

func (v *viewer) watch(pace pace, grow func()) error {
	var working sync.WaitGroup
	defer working.Wait()
	defer v.end(nil)
	over := time.AfterFunc(pace.longest, func() { v.stop(nodelink.CameraTimeOver) })
	defer over.Stop()
	silent := time.AfterFunc(pace.silence, func() { v.stop(nodelink.CameraLeft) })
	defer silent.Stop()
	working.Go(func() { v.end(v.listen(func() { silent.Reset(pace.silence) }, grow)) })
	working.Go(func() { v.end(v.show()) })
	<-v.life.Done()
	return context.Cause(v.life)
}

func (v *viewer) listen(heard, grow func()) error {
	for {
		var input nodelink.CameraInput
		if err := v.line.Receive(v.life, &input); err != nil {
			return err
		}
		heard()
		if input.Quality != nil && !input.Quality.Valid() {
			return errInvalidRequest
		}
		v.mutex.Lock()
		v.gate.release(input.Acknowledged)
		if input.Quality != nil {
			v.gate.quality = *input.Quality
		}
		v.mutex.Unlock()
		if input.Quality != nil {
			grow()
		}
	}
}

func (v *viewer) show() error {
	painter, broken := newPainter(), 0
	for {
		select {
		case <-v.life.Done():
			return context.Cause(v.life)
		case <-v.skipped:
			if err := v.line.Send(v.life, nodelink.CameraOutput{Skipped: true}); err != nil {
				return err
			}
		case taken := <-v.frames:
			takenAt := time.Now()
			v.mutex.Lock()
			longestSide, mostBytes := v.gate.quality.LongestSide, v.gate.mostBytes()
			v.mutex.Unlock()
			picture, err := painter.paint(taken, longestSide, mostBytes)
			switch {
			case errors.Is(err, errBroken):
				if broken++; broken == mostBroken {
					return endedAs(nodelink.CameraOther, err)
				}
				v.rest()
				continue
			case err != nil:
				return endedAs(nodelink.CameraOther, err)
			case len(picture) > nodelink.CameraPictureLimit:
				return endedAs(nodelink.CameraOther, fmt.Errorf("a picture has %d bytes", len(picture)))
			}
			broken = 0
			v.mutex.Lock()
			v.gate.sends(len(picture))
			v.mutex.Unlock()
			if err := v.line.Send(v.life, nodelink.CameraOutput{TakenAt: takenAt.UnixMilli(), Picture: picture}); err != nil {
				return err
			}
			v.rest()
		}
	}
}

func (v *viewer) rest() {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	v.gate.isWorking = false
}
