package camera

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/time/rate"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	pictureHead   = 16
	longestSent   = 16 << 20
	sendTimeout   = 5 * time.Second
	openingLasts  = 10 * time.Second
	refusedEvery  = time.Minute
	noPictureWord = "the app sent something else than a picture"
)

var (
	errAppClosed = endedAs(nodelink.CameraAppClosed, nil)
	errNotShown  = endedAs(nodelink.CameraNobodyThere, errors.New("the app cannot show the message"))
)

type App struct {
	logger  *slog.Logger
	key     string
	proving time.Duration
	refused rate.Sometimes
	changed chan struct{}

	mutex sync.Mutex
	line  *appLine
	last  uint32
}

type appLine struct {
	socket *websocket.Conn
	life   context.Context
	end    context.CancelFunc
	ready  chan<- struct{}

	mutex   sync.Mutex
	isReady bool
	list    nodelink.CameraList
	lenses  map[uint32]*appLens
	asked   uint32
	answer  chan bool
	gone    func(nodelink.CameraEnd)
}

type fromApp struct {
	Cameras  *[]nodelink.Camera `json:"cameras"`
	Lacks    nodelink.CameraEnd `json:"lacks"`
	Shown    uint32             `json:"shown"`
	NotShown uint32             `json:"notShown"`
	Opened   uint32             `json:"opened"`
	Ended    *endedInApp        `json:"ended"`
	Stop     bool               `json:"stop"`
}

type endedInApp struct {
	Number uint32             `json:"number"`
	Why    nodelink.CameraEnd `json:"why"`
}

type toApp struct {
	Show  *shownInApp  `json:"show,omitempty"`
	Open  *openedInApp `json:"open,omitempty"`
	Close uint32       `json:"close,omitempty"`
}

type shownInApp struct {
	Number  uint32   `json:"number"`
	Lookers []looker `json:"lookers"`
}

type openedInApp struct {
	Number          uint32 `json:"number"`
	CameraID        string `json:"cameraId"`
	LongestSide     int    `json:"longestSide"`
	FramesPerSecond int    `json:"framesPerSecond"`
}

func NewApp(logger *slog.Logger) *App {
	return &App{logger: logger, key: rand.Text(), proving: provingLasts, refused: rate.Sometimes{Interval: refusedEvery}, changed: make(chan struct{}, 1)}
}

func (a *App) Key() string { return a.key }

func (a *App) Changed() <-chan struct{} { return a.changed }

func (a *App) IsThere() bool {
	line := a.current()
	if line == nil {
		return false
	}
	line.mutex.Lock()
	defer line.mutex.Unlock()
	return line.isReady
}

func (a *App) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	socket, err := websocket.Accept(response, request, nil)
	if err != nil {
		a.logger.Debug("the app cannot connect", "error", err)
		return
	}
	defer func() { _ = socket.CloseNow() }()
	if err := a.meet(request.Context(), socket, request.Host); err != nil {
		a.refused.Do(func() { a.logger.Warn("a program on this computer did not prove that it is the app", "error", err) })
		if !errors.Is(err, websocket.ErrMessageTooBig) {
			_ = socket.Close(statusUnproven, unprovenWord)
		}
		return
	}
	socket.SetReadLimit(longestSent)
	life, end := context.WithCancel(request.Context())
	defer end()
	arriving := &appLine{socket: socket, life: life, end: end, ready: a.changed, lenses: map[uint32]*appLens{}}
	a.mutex.Lock()
	before := a.line
	a.line = arriving
	a.mutex.Unlock()
	if before != nil {
		before.end()
	}
	a.logger.Info("the app gives the cameras of this computer")
	err = arriving.listen()
	a.mutex.Lock()
	isReplaced := a.line != arriving
	if !isReplaced {
		a.line = nil
	}
	a.mutex.Unlock()
	arriving.lose()
	if !isReplaced {
		poke.Send(a.changed)
	}
	a.logger.Info("the app gives no cameras any more", "error", err)
}

func (a *App) current() *appLine {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return a.line
}

func (a *App) number() uint32 {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.last++
	return a.last
}

func (a *App) Close() {
	if line := a.current(); line != nil {
		line.end()
	}
}

func (a *App) List(context.Context) nodelink.CameraList {
	line := a.current()
	if line == nil {
		return nodelink.CameraList{Lacks: nodelink.CameraAppClosed}
	}
	line.mutex.Lock()
	defer line.mutex.Unlock()
	if !line.isReady {
		return nodelink.CameraList{Lacks: nodelink.CameraAppClosed}
	}
	return line.list
}

func (a *App) Show(ctx context.Context, lookers []looker, gone func(nodelink.CameraEnd)) error {
	line := a.current()
	if line == nil {
		return errAppClosed
	}
	number, answer := a.number(), make(chan bool, 1)
	line.mutex.Lock()
	line.asked, line.answer, line.gone = number, answer, gone
	line.mutex.Unlock()
	if err := line.send(toApp{Show: &shownInApp{Number: number, Lookers: lookers}}); err != nil {
		return errAppClosed
	}
	select {
	case isShown := <-answer:
		if !isShown {
			return errNotShown
		}
		return nil
	case <-line.life.Done():
		return errAppClosed
	case <-ctx.Done():
		return errNotShown
	}
}

func (a *App) Remove() {
	line := a.current()
	if line == nil {
		return
	}
	line.mutex.Lock()
	line.gone, line.asked = nil, 0
	line.mutex.Unlock()
	_ = line.send(toApp{Show: &shownInApp{Number: a.number(), Lookers: []looker{}}})
}

func (a *App) Open(ctx context.Context, cameraID string, wanted wish) (lens, error) {
	line := a.current()
	if line == nil {
		return nil, errAppClosed
	}
	opened := &appLens{line: line, number: a.number(), given: wanted, opened: make(chan struct{}, 1), ended: make(chan error, 1), frames: make(chan frame, 1)}
	line.mutex.Lock()
	line.lenses[opened.number] = opened
	line.mutex.Unlock()
	if err := line.send(toApp{Open: &openedInApp{Number: opened.number, CameraID: cameraID, LongestSide: wanted.side, FramesPerSecond: wanted.frames}}); err != nil {
		opened.Close()
		return nil, errAppClosed
	}
	ctx, cancel := context.WithTimeout(ctx, openingLasts)
	defer cancel()
	select {
	case <-opened.opened:
		return opened, nil
	case err := <-opened.ended:
		opened.Close()
		return nil, err
	case <-line.life.Done():
		opened.Close()
		return nil, errAppClosed
	case <-ctx.Done():
		opened.Close()
		return nil, endedAs(nodelink.CameraOther, context.Cause(ctx))
	}
}

func (l *appLine) send(message toApp) error {
	encoded, err := json.Marshal(message)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(l.life, sendTimeout)
	defer cancel()
	return l.socket.Write(ctx, websocket.MessageText, encoded)
}

func (l *appLine) listen() error {
	for {
		kind, data, err := l.socket.Read(l.life)
		if err != nil {
			return err
		}
		if kind == websocket.MessageBinary {
			if !l.take(data) {
				return errors.New(noPictureWord)
			}
			continue
		}
		var said fromApp
		if err := json.Unmarshal(data, &said); err != nil {
			return err
		}
		l.hear(said)
	}
}

func (l *appLine) hear(said fromApp) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if said.Cameras != nil {
		l.list = nodelink.CameraList{Items: *said.Cameras}
		if said.Lacks != "" {
			l.list.Lacks = reasonOf(said.Lacks)
		}
		if !l.isReady {
			l.isReady = true
			poke.Send(l.ready)
		}
	}
	if opened := l.lenses[said.Opened]; opened != nil {
		opened.tellOpened()
	}
	if said.Ended != nil {
		if ended := l.lenses[said.Ended.Number]; ended != nil {
			ended.tellEnded(endedAs(reasonOf(said.Ended.Why), nil))
		}
	}
	if said.Stop {
		l.vanish(nodelink.CameraStopped)
	}
	if l.asked == 0 || said.Shown != l.asked && said.NotShown != l.asked {
		return
	}
	isShown := said.Shown == l.asked
	select {
	case l.answer <- isShown:
	default:
	}
	if !isShown {
		l.vanish(nodelink.CameraNobodyThere)
	}
}

func reasonOf(said nodelink.CameraEnd) nodelink.CameraEnd {
	switch said {
	case nodelink.CameraInUse, nodelink.CameraUnplugged, nodelink.CameraNotAllowed:
		return said
	default:
		return nodelink.CameraOther
	}
}

func (l *appLine) vanish(why nodelink.CameraEnd) {
	if l.gone != nil {
		go l.gone(why)
	}
}

func (l *appLine) lose() {
	l.mutex.Lock()
	gone := l.gone
	l.mutex.Unlock()
	if gone != nil {
		gone(nodelink.CameraAppClosed)
	}
}

func (l *appLine) take(data []byte) bool {
	if len(data) < pictureHead {
		return false
	}
	number := binary.BigEndian.Uint32(data[4:])
	taken := frame{
		format: format(data[:4]),
		width:  int(binary.BigEndian.Uint32(data[8:])),
		height: int(binary.BigEndian.Uint32(data[12:])),
		data:   data[pictureHead:],
		isKept: true,
	}
	l.mutex.Lock()
	seen := l.lenses[number]
	l.mutex.Unlock()
	if seen != nil {
		seen.put(taken)
	}
	return true
}

type appLens struct {
	line   *appLine
	number uint32
	given  wish
	opened chan struct{}
	ended  chan error
	frames chan frame
}

func (l *appLens) tellOpened() {
	select {
	case l.opened <- struct{}{}:
	default:
	}
}

func (l *appLens) tellEnded(reason error) {
	select {
	case l.ended <- reason:
	default:
	}
}

func (l *appLens) put(taken frame) {
	select {
	case <-l.frames:
	default:
	}
	select {
	case l.frames <- taken:
	default:
	}
}

func (l *appLens) Gives() wish { return l.given }

func (l *appLens) Watch(ctx context.Context, see func(frame)) error {
	for {
		select {
		case taken := <-l.frames:
			see(taken)
		case err := <-l.ended:
			return err
		case <-l.line.life.Done():
			return errAppClosed
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (l *appLens) Close() {
	l.line.mutex.Lock()
	delete(l.line.lenses, l.number)
	l.line.mutex.Unlock()
	_ = l.line.send(toApp{Close: l.number})
}
