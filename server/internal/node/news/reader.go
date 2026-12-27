package news

import (
	"context"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/events"
)

type topic string

const (
	withdrawn     topic = "withdrawn"
	announced     topic = "announced"
	approvals     topic = "approvals"
	health        topic = "health"
	notes         topic = "notes"
	jobs          topic = "jobs"
	sessions      topic = "sessions"
	notifications topic = "notifications"
	files         topic = "files"
	arrivals      topic = "arrivals"
)

var topics = []topic{withdrawn, approvals, announced, health, notes, jobs, sessions, notifications, arrivals, files}

var topicsOf = map[events.Type][]topic{
	events.MessageWithdrawn:      {withdrawn},
	events.MessageAnnounced:      {announced},
	events.NotificationCreated:   {notifications},
	events.NotificationDismissed: {notifications},
	events.NoteCreated:           {notes},
	events.FileCreated:           {files},
	events.FileGroupUpdated:      {files},
	events.FileArrived:           {arrivals},
	events.JobUpdated:            {jobs, health},
	events.AgentApprovalUpdated:  {approvals},
	events.AgentSessionUpdated:   {sessions},
}

const (
	newest = "100"

	longestTitle = 200
	longestBody  = 1000
)

type hub interface {
	Read(ctx context.Context, path string, query url.Values, result any) error
}

type source interface {
	read(ctx context.Context) ([]piece, error)
}

type remembering interface {
	goOnAfter(latest string, now time.Time)
	latest() (id string, known bool)
}

type reader struct {
	hub     hub
	logger  *slog.Logger
	sources map[topic]source
	names   *deviceNames
	ownID   string

	waiting        func(requests int)
	withdraw       func(items []withdrawal)
	dismiss        func(items []withdrawal)
	nodeTellsFiles func() bool
}

func newReader(hub hub, logger *slog.Logger, waiting func(requests int)) *reader {
	r := &reader{hub: hub, logger: logger, names: &deviceNames{hub: hub}, waiting: waiting, nodeTellsFiles: func() bool { return false }}
	r.withdraw, r.dismiss = func([]withdrawal) {}, func([]withdrawal) {}
	r.sources = map[topic]source{
		withdrawn:     &withdrawals{hub: hub, withdraw: func(items []withdrawal) { r.withdraw(items) }},
		announced:     r.announcements(),
		notifications: r.notifications(),
		notes:         r.notes(),
		files:         r.files(),
		arrivals:      r.arrivals(),
		jobs:          r.jobs(),
		approvals:     r.approvals(),
		health:        r.health(),
		sessions:      r.sessions(),
	}
	return r
}

func (r *reader) read(ctx context.Context, asked []topic) (pieces []piece, failed []topic) {
	for _, topic := range asked {
		found, err := r.sources[topic].read(ctx)
		if err != nil {
			failed = append(failed, topic)
			if ctx.Err() == nil {
				r.logger.Warn("read what is new", "topic", topic, "error", err)
			}
			continue
		}
		for _, one := range found {
			one.Title, one.Body = shorten(one.Title, longestTitle), shorten(one.Body, longestBody)
			one.source = shorten(one.source, longestTitle)
			pieces = append(pieces, one)
		}
	}
	return pieces, failed
}

func (r *reader) goOnAfter(shown map[topic]string, now time.Time) {
	for topic, latest := range shown {
		if source, able := r.sources[topic].(remembering); able {
			source.goOnAfter(latest, now)
		}
	}
}

func (r *reader) shown() map[topic]string {
	shown := map[topic]string{}
	for topic, source := range r.sources {
		if able, remembers := source.(remembering); remembers {
			if latest, known := able.latest(); known {
				shown[topic] = latest
			}
		}
	}
	return shown
}

func shorten(text string, longest int) string {
	text = strings.ToValidUTF8(text, "\uFFFD")
	letters := 0
	for index := range text {
		if letters == longest {
			return text[:index]
		}
		letters++
	}
	return text
}

func list[Item any](hub hub, path string, query url.Values) func(context.Context) (page[Item], error) {
	return func(ctx context.Context) (page[Item], error) {
		var listed page[Item]
		err := hub.Read(ctx, path, query, &listed)
		return listed, err
	}
}
