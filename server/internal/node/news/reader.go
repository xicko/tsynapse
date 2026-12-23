package news

import (
	"context"
	"log/slog"
	"net/url"
	"strings"

	"github.com/xicko/tsynapse/server/internal/events"
)

type topic string

const (
	notifications topic = "notifications"
	notes         topic = "notes"
	files         topic = "files"
	jobs          topic = "jobs"
	approvals     topic = "approvals"
)

var topics = []topic{notifications, notes, files, jobs, approvals}

var topicOf = map[events.Type]topic{
	events.NotificationCreated:  notifications,
	events.NoteCreated:          notes,
	events.FileCreated:          files,
	events.JobUpdated:           jobs,
	events.AgentApprovalUpdated: approvals,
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
	read(ctx context.Context) ([]Message, error)
}

type reader struct {
	hub     hub
	logger  *slog.Logger
	sources map[topic]source
	ownID   string
}

func newReader(hub hub, logger *slog.Logger) *reader {
	r := &reader{hub: hub, logger: logger}
	r.sources = map[topic]source{
		notifications: r.notifications(),
		notes:         r.notes(),
		files:         r.files(),
		jobs:          r.jobs(),
		approvals:     r.approvals(),
	}
	return r
}

func (r *reader) read(ctx context.Context, asked []topic) (messages []Message, failed []topic) {
	for _, topic := range asked {
		found, err := r.sources[topic].read(ctx)
		if err != nil {
			failed = append(failed, topic)
			if ctx.Err() == nil {
				r.logger.Warn("read what is new", "topic", topic, "error", err)
			}
			continue
		}
		for _, message := range found {
			messages = append(messages, Message{Title: shorten(message.Title, longestTitle), Body: shorten(message.Body, longestBody)})
		}
	}
	return messages, failed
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
