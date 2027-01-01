//go:build madeupcamera

package camera

import (
	"context"
	"log/slog"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/camera/cameratest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	NeedsApp = false

	movingCamera = "made-up"
	busyCamera   = "made-up-in-use"
	madeUpFrames = 30
)

type madeUpEye struct{}

type madeUpLens struct {
	given wish
}

type madeUpNotice struct {
	logger *slog.Logger
}

func ofThisComputer(_ *App, logger *slog.Logger) (eye, notice) {
	return madeUpEye{}, madeUpNotice{logger: logger}
}

func (madeUpEye) List(context.Context) nodelink.CameraList {
	return nodelink.CameraList{Items: []nodelink.Camera{{ID: movingCamera, Name: "Made-up camera"}, {ID: busyCamera, Name: "Camera in use"}}}
}

func (madeUpEye) Open(_ context.Context, cameraID string, wanted wish) (lens, error) {
	switch cameraID {
	case movingCamera:
		return madeUpLens{given: wish{side: wanted.side, frames: madeUpFrames}}, nil
	case busyCamera:
		return nil, endedAs(nodelink.CameraInUse, nil)
	default:
		return nil, endedAs(nodelink.CameraUnplugged, nil)
	}
}

func (l madeUpLens) Gives() wish { return l.given }

func (l madeUpLens) Watch(ctx context.Context, see func(frame)) error {
	ticks := time.NewTicker(time.Second / madeUpFrames)
	defer ticks.Stop()
	width, height := l.given.side/2*2, l.given.side*9/16/2*2
	for step := 0; ; step++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticks.C:
			see(frame{format: MJPG, width: width, height: height, data: cameratest.JPEG(width, height, step), isKept: true})
		}
	}
}

func (madeUpLens) Close() {}

func (n madeUpNotice) Show(_ context.Context, lookers []looker, _ func(nodelink.CameraEnd)) error {
	n.logger.Info("somebody looks at the made-up camera", "lookers", len(lookers))
	return nil
}

func (n madeUpNotice) Remove() {
	n.logger.Info("nobody looks at the made-up camera any more")
}
