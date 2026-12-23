package news

import (
	"context"
	"net/url"
	"slices"
	"strings"
	"time"
)

type sender struct {
	DeviceID string `json:"deviceId"`
}

func (s sender) device() string { return s.DeviceID }

type notification struct {
	sender
	ID      string `json:"id"`
	AppID   string `json:"appId"`
	AppName string `json:"appName"`
	Title   string `json:"title"`
	Body    string `json:"body"`
}

type note struct {
	sender
	ID         string `json:"id"`
	DeviceName string `json:"deviceName"`
	Body       string `json:"body"`
}

type file struct {
	sender
	ID          string `json:"id"`
	Name        string `json:"name"`
	RecipientID string `json:"recipientId"`
}

type job struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Parameters struct {
		Message string `json:"message"`
	} `json:"parameters"`
	LastRun *struct {
		ID         string     `json:"id"`
		Status     string     `json:"status"`
		Message    string     `json:"message"`
		FinishedAt *time.Time `json:"finishedAt"`
	} `json:"lastRun"`
}

type approval struct {
	ID   string `json:"id"`
	Tool string `json:"tool"`
}

type device struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
}

func newestItems() url.Values {
	return url.Values{"limit": {newest}}
}

func (r *reader) notifications() source {
	return &feed[notification]{
		list: list[notification](r.hub, "/notifications", newestItems()),
		idOf: func(item notification) string { return item.ID },
		describe: func(ctx context.Context, items []notification) ([]Message, error) {
			foreign, err := fromOthers(ctx, r, items)
			if err != nil || len(foreign) == 0 {
				return nil, err
			}
			names, err := r.deviceNames(ctx)
			if err != nil {
				return nil, err
			}
			return each(foreign, func(item notification) Message {
				app := item.AppName
				if app == "" {
					app = item.AppID
				}
				return Message{Title: join(": ", names[item.DeviceID], app), Body: join(" · ", item.Title, item.Body)}
			}), nil
		},
	}
}

func (r *reader) notes() source {
	return &feed[note]{
		list: list[note](r.hub, "/notes", newestItems()),
		idOf: func(item note) string { return item.ID },
		describe: func(ctx context.Context, items []note) ([]Message, error) {
			foreign, err := fromOthers(ctx, r, items)
			return each(foreign, func(item note) Message {
				return Message{Title: firstLabel(item.DeviceName), Body: item.Body}
			}), err
		},
	}
}

func (r *reader) files() source {
	return &feed[file]{
		list: list[file](r.hub, "/files", newestItems()),
		idOf: func(item file) string { return item.ID },
		describe: func(ctx context.Context, items []file) ([]Message, error) {
			foreign, err := fromOthers(ctx, r, items)
			forOthers := func(item file) bool { return item.RecipientID != "" && item.RecipientID != r.ownID }
			return each(slices.DeleteFunc(foreign, forOthers), func(item file) Message {
				return Message{Title: "New file", Body: item.Name}
			}), err
		},
	}
}

func (r *reader) jobs() source {
	everyJob := list[job](r.hub, "/jobs", newestItems())
	return &feed[job]{
		list: func(ctx context.Context) (page[job], error) {
			listed, err := everyJob(ctx)
			var finished []job
			for _, item := range listed.Items {
				if item.LastRun != nil && item.LastRun.FinishedAt != nil {
					finished = append(finished, item)
				}
			}
			listed.Items = finished
			return listed, err
		},
		idOf: func(item job) string { return item.LastRun.ID },
		describe: func(_ context.Context, items []job) ([]Message, error) {
			var messages []Message
			for _, item := range items {
				if body := messageOf(item); body != "" {
					messages = append(messages, Message{Title: item.Name, Body: body})
				}
			}
			return messages, nil
		},
	}
}

func messageOf(finished job) string {
	switch {
	case finished.Kind == "reminder":
		return finished.Parameters.Message
	case finished.Kind == "day_count" && finished.LastRun.Status == "succeeded":
		return finished.LastRun.Message
	default:
		return ""
	}
}

func (r *reader) approvals() source {
	query := newestItems()
	query.Set("status", "pending")
	return &feed[approval]{
		list: list[approval](r.hub, "/agent-approvals", query),
		idOf: func(item approval) string { return item.ID },
		describe: func(_ context.Context, items []approval) ([]Message, error) {
			return each(items, func(item approval) Message {
				return Message{Title: "An agent needs your approval", Body: "It wants to use " + item.Tool}
			}), nil
		},
	}
}

func (r *reader) deviceNames(ctx context.Context) (map[string]string, error) {
	var listed page[device]
	if err := r.hub.Read(ctx, "/devices", nil, &listed); err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, device := range listed.Items {
		names[device.ID] = device.DisplayName
	}
	return names, nil
}

func fromOthers[Item interface{ device() string }](ctx context.Context, r *reader, items []Item) ([]Item, error) {
	if r.ownID == "" {
		var me sender
		if err := r.hub.Read(ctx, "/me", nil, &me); err != nil {
			return nil, err
		}
		r.ownID = me.DeviceID
	}
	var foreign []Item
	for _, item := range items {
		if item.device() != r.ownID {
			foreign = append(foreign, item)
		}
	}
	return foreign, nil
}

func each[Item any](items []Item, describe func(Item) Message) []Message {
	messages := make([]Message, 0, len(items))
	for _, item := range items {
		messages = append(messages, describe(item))
	}
	return messages
}

func join(separator string, parts ...string) string {
	var filled []string
	for _, part := range parts {
		if part != "" {
			filled = append(filled, part)
		}
	}
	return strings.Join(filled, separator)
}

func firstLabel(deviceName string) string {
	label, _, _ := strings.Cut(deviceName, ".")
	if label == "" {
		return "Unknown device"
	}
	return label
}
