package camera

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	showingLasts = 10 * time.Second
	partingLasts = 2 * time.Second

	inUse = "somebody looks at the camera of this computer"
)

var (
	errInvalidRequest = nodelink.Errorf(nodelink.CodeInvalid, "the request is not valid")

	usualPace = pace{closes: 2 * time.Second, silence: 20 * time.Second, longest: nodelink.LongestCameraView, stalled: 10 * time.Second}
)

type wish struct {
	side   int
	frames int
}

type eye interface {
	List(ctx context.Context) nodelink.CameraList
	Open(ctx context.Context, cameraID string, wanted wish) (lens, error)
}

type lens interface {
	Gives() wish
	Watch(ctx context.Context, see func(frame)) error
	Close()
}

type notice interface {
	Show(ctx context.Context, lookers []looker, gone func(nodelink.CameraEnd)) error
	Remove()
}

type pace struct {
	closes  time.Duration
	silence time.Duration
	longest time.Duration
	stalled time.Duration
}

type Cameras struct {
	eye    eye
	notice notice
	pace   pace
	logger *slog.Logger

	telling sync.Mutex

	mutex   sync.Mutex
	viewers []*viewer
	open    map[string]*watched
	told    []looker
	isShown bool
}

func New(app *App, logger *slog.Logger) *Cameras {
	eye, notice := ofThisComputer(app, logger)
	return newCameras(eye, notice, usualPace, logger)
}

func newCameras(eye eye, notice notice, pace pace, logger *slog.Logger) *Cameras {
	return &Cameras{eye: eye, notice: notice, pace: pace, logger: logger, open: map[string]*watched{}}
}

func (c *Cameras) Capability() nodelink.Capability { return nodelink.CapabilityCamera }

func (c *Cameras) Available(context.Context) error { return nil }

func (c *Cameras) Run(context.Context, node.Caller) error { return nil }

func (c *Cameras) Handlers(node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{nodelink.MethodCameraList: c.list, nodelink.MethodCameraWatch: c.watch}
}

func (c *Cameras) Busy() string {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if len(c.viewers) > 0 {
		return inUse
	}
	return ""
}

func (c *Cameras) Holds() string { return c.Busy() }

func (c *Cameras) Close() {
	c.stopAll(nodelink.CameraOther)
	c.mutex.Lock()
	var closing []*watched
	for _, held := range c.open {
		closing = append(closing, held)
	}
	c.mutex.Unlock()
	for _, held := range closing {
		<-held.closed
	}
}

func (c *Cameras) list(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
	known := c.eye.List(ctx)
	known.Items = append([]nodelink.Camera{}, known.Items[:min(len(known.Items), nodelink.MostCameras)]...)
	return known, nil
}

func (c *Cameras) watch(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	var request nodelink.CameraOpen
	if err := json.Unmarshal(body, &request); err != nil || !request.Quality.Valid() || request.CameraID == "" {
		return nil, errInvalidRequest
	}
	opened := newViewer(ctx, request, stream)
	defer opened.end(nil)
	err := c.look(opened)
	known, isKnown := errors.AsType[*ending](err)
	if !isKnown {
		return nil, err
	}
	c.logger.Info("a look at the camera ended", "reason", known.why, "error", known.cause)
	parting, cancel := context.WithTimeout(context.WithoutCancel(ctx), partingLasts)
	defer cancel()
	return nil, stream.Send(parting, nodelink.CameraOutput{Ended: known.why})
}

func (c *Cameras) look(v *viewer) error {
	if !c.enter(v) {
		return endedAs(nodelink.CameraFull, nil)
	}
	defer c.exit(v)
	if err := c.announce(); err != nil {
		return err
	}
	if v.life.Err() != nil {
		return context.Cause(v.life)
	}
	held, err := c.hold(v)
	if held != nil {
		defer c.letGo(held, v)
	}
	if err != nil {
		return err
	}
	if err := v.line.Send(v.life, nodelink.CameraOutput{Accepted: true}); err != nil {
		return cmp.Or(context.Cause(v.life), err)
	}
	return v.watch(c.pace, func() {
		c.mutex.Lock()
		defer c.mutex.Unlock()
		held.fit()
	})
}

func (c *Cameras) enter(v *viewer) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if len(c.viewers) == nodelink.MostCameraViewers {
		return false
	}
	c.viewers = append(c.viewers, v)
	return true
}

func (c *Cameras) exit(v *viewer) {
	c.mutex.Lock()
	c.viewers = slices.DeleteFunc(c.viewers, func(other *viewer) bool { return other == v })
	c.mutex.Unlock()
	_ = c.announce()
}

func (c *Cameras) announce() error {
	c.telling.Lock()
	defer c.telling.Unlock()
	c.mutex.Lock()
	lookers := make([]looker, 0, len(c.viewers))
	for _, one := range c.viewers {
		if one.life.Err() == nil {
			lookers = append(lookers, one.looker)
		}
	}
	isOver := len(lookers) == 0 && len(c.open) == 0 && c.isShown
	isKnown := len(lookers) == 0 || slices.Equal(c.told, lookers)
	c.mutex.Unlock()
	if isOver {
		c.notice.Remove()
		c.tell(nil)
	}
	if isKnown {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), showingLasts)
	defer cancel()
	c.tell(lookers)
	if err := c.notice.Show(ctx, lookers, c.stopAll); err != nil {
		c.logger.Warn("the message about the camera cannot be shown", "error", err)
		c.stopAll(whyOf(err))
		return err
	}
	return nil
}

func (c *Cameras) tell(lookers []looker) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.told, c.isShown = lookers, len(lookers) > 0
}

func (c *Cameras) stopAll(why nodelink.CameraEnd) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.told = nil
	for _, one := range c.viewers {
		one.stop(why)
	}
	for _, held := range c.open {
		held.leave(endedAs(why, nil))
	}
}
