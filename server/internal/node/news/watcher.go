package news

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/applines"
	"github.com/xicko/tsynapse/server/internal/node/clipboard"
	"github.com/xicko/tsynapse/server/internal/node/idle"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	lookInterval = 5 * time.Second
	looksToPing  = 4
	pingInterval = looksToPing * lookInterval
	pingTimeout  = 10 * time.Second
	wokenTimeout = 5 * time.Second
)

type About struct {
	Category       string `json:"category,omitempty"`
	ChatWith       string `json:"chatWith,omitempty"`
	ApprovalID     string `json:"approvalId,omitempty"`
	DeviceID       string `json:"deviceId,omitempty"`
	FileID         string `json:"fileId,omitempty"`
	Folder         string `json:"folder,omitempty"`
	GroupID        string `json:"groupId,omitempty"`
	JobID          string `json:"jobId,omitempty"`
	NoteID         string `json:"noteId,omitempty"`
	NotificationID string `json:"notificationId,omitempty"`
	ProjectID      string `json:"projectId,omitempty"`
	PullRequest    string `json:"pullRequest,omitempty"`
	RuleID         string `json:"ruleId,omitempty"`
	SessionID      string `json:"sessionId,omitempty"`
	Shows          string `json:"shows,omitempty"`
	Tmux           string `json:"tmux,omitempty"`
	URL            string `json:"url,omitempty"`
}

type Message struct {
	Name  string `json:"name,omitempty"`
	Title string `json:"title"`
	Body  string `json:"body"`
	About About  `json:"about,omitzero"`
	Code  *Code  `json:"code,omitempty"`
}

type Code struct {
	Text        string `json:"text"`
	SecondsLeft int    `json:"secondsLeft"`
}

type Withdrawal struct {
	Names []string `json:"withdraw"`
}

type Waiting struct {
	Requests int `json:"waiting"`
}

type Watcher struct {
	hub      *node.HubClient
	tailnet  node.Network
	app      *applines.Speaker
	desk     *desk
	presence *presence
	readings *readings
	names    *deviceNames
	received *telling[received]
	copying  *copying
	logger   *slog.Logger

	isSilent bool
}

func New(settings config.Node, memoryFile string, nodeTellsFiles func() bool, output io.Writer, logger *slog.Logger) (*Watcher, error) {
	hub, err := node.NewHubClient(settings)
	if err != nil {
		return nil, err
	}
	app := applines.NewSpeaker(output)
	show := func(message Message) error { return app.Say(message) }
	watcher := &Watcher{hub: hub, tailnet: node.NewTailnet(settings), app: app, presence: newPresence(hub, logger), logger: logger, isSilent: settings.NewsSilent}
	reader := newReader(hub, logger, func(requests int) {
		if err := app.Say(Waiting{Requests: requests}); err != nil {
			watcher.desk.broken = fmt.Errorf("pass on how many requests wait: %w", err)
		}
	})
	reader.nodeTellsFiles = nodeTellsFiles
	watcher.names = reader.names
	takeAway := func(names []string) {
		for lot := range slices.Chunk(names, namesInLine) {
			if err := app.Say(Withdrawal{Names: lot}); err != nil {
				watcher.desk.broken = fmt.Errorf("pass on what was withdrawn: %w", err)
			}
		}
	}
	reader.withdraw = func(items []withdrawal) {
		names, unknown := watcher.desk.board.withdraw(items)
		takeAway(slices.Concat(names, unknown))
	}
	reader.dismiss = func(items []withdrawal) {
		names, _ := watcher.desk.board.withdraw(items)
		takeAway(names)
	}
	shownBefore, err := openMemory(memoryFile)
	if err != nil {
		logger.Warn("start without knowing what was shown before", "error", err)
	}
	reader.goOnAfter(shownBefore.saved, time.Now())
	watcher.desk = newDesk(reader.read, show)
	language := newTongue(hub, logger).spoken
	watcher.desk.language = language
	watcher.readings = newReadings(watcher.desk.board, hub, idle.Time, logger)
	watcher.received = newReceived(hub, logger)
	watcher.desk.passedOn = func(message told) { watcher.received.add(message.received()...) }
	watcher.desk.remember = func() {
		if err := shownBefore.save(reader.shown()); err != nil {
			logger.Warn("what was shown may be shown again after a restart", "error", err)
		}
	}
	if settings.NewsClipboard {
		shared, err := clipboard.NewHub(settings)
		if err != nil {
			return nil, err
		}
		watcher.copying = newCopying(shared, hub, language, app.Say, logger)
	}
	return watcher, nil
}

func (w *Watcher) Listen(ctx context.Context, input io.Reader) {
	applines.Hear(input, w.logger, func(line said) {
		w.readings.hear(ctx, line)
		if w.copying != nil {
			w.copying.hear(line)
		}
	})
}

func (w *Watcher) Run(ctx context.Context) error {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	node.KeepLinked(ctx, w.tailnet, w.logger, func(ctx context.Context) error {
		err := w.follow(ctx)
		if broken := w.broken(); broken != nil {
			stop(broken)
		}
		return err
	})
	return w.broken()
}

func (w *Watcher) broken() error {
	return cmp.Or(w.desk.broken, w.app.Failure())
}

func (w *Watcher) follow(ctx context.Context) error {
	connection, device, err := w.hub.Events(ctx)
	if err != nil {
		return err
	}
	node.ReportLinked(w.logger, device, []nodelink.Capability{})
	return w.stay(ctx, connection)
}

func (w *Watcher) stay(ctx context.Context, connection *websocket.Conn) error {
	defer func() { _ = connection.CloseNow() }()
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error { return w.listen(ctx, connection) })
	group.Go(func() error { return keepAlive(ctx, connection) })
	if !w.isSilent {
		group.Go(func() error { return w.desk.run(ctx) })
		group.Go(func() error { return w.presence.run(ctx) })
		group.Go(func() error { return w.readings.run(ctx) })
		group.Go(func() error { return w.received.run(ctx) })
	}
	if w.copying != nil {
		group.Go(func() error { return w.copying.run(ctx) })
	}
	return group.Wait()
}

func (w *Watcher) listen(ctx context.Context, connection *websocket.Conn) error {
	for {
		_, content, err := connection.Read(ctx)
		if err != nil {
			return fmt.Errorf("read the events of the hub: %w", err)
		}
		var event struct {
			Type events.Type `json:"type"`
			Data struct {
				Numbers   *struct{} `json:"numbers"`
				HoldsCode bool      `json:"holdsCode"`
			} `json:"data"`
		}
		if err := json.Unmarshal(content, &event); err != nil {
			return fmt.Errorf("decode an event of the hub: %w", err)
		}
		if event.Data.Numbers != nil {
			continue
		}
		w.names.receive(event.Type)
		w.desk.receive(event.Type)
		if event.Data.HoldsCode {
			w.desk.hurry()
		}
		if w.copying != nil {
			w.copying.receive(event.Type)
		}
	}
}

func keepAlive(ctx context.Context, connection *websocket.Conn) error {
	ticker := time.NewTicker(lookInterval)
	defer ticker.Stop()
	naps := nodelink.WatchNaps(time.Now)
	for looks := 1; ; looks++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
		patience := pingTimeout
		if naps.After(lookInterval) > 0 {
			patience = wokenTimeout
		} else if looks%looksToPing != 0 {
			continue
		}
		if err := ping(ctx, connection, patience); err != nil {
			return fmt.Errorf("the hub does not answer: %w", err)
		}
		naps.After(0)
	}
}

func ping(ctx context.Context, connection *websocket.Conn, patience time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	return connection.Ping(ctx)
}
