package news

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	aWeek          = 7 * 24 * time.Hour
	halfADay       = 12 * time.Hour
	recentSessions = "20"
)

var outcomes = map[string]string{"idle": "Finished", "failed": "Failed"}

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
	title       string
	count       int
}

type arrival struct {
	ID          string `json:"id"`
	SenderID    string `json:"senderId"`
	RecipientID string `json:"recipientId"`
	Name        string `json:"name"`
	Way         string `json:"way"`

	Group *arrivedGroup `json:"group"`
}

type job struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Parameters struct {
		Message string `json:"message"`
	} `json:"parameters"`
	Healthy *bool `json:"healthy"`
	LastRun *struct {
		ID         string     `json:"id"`
		Status     string     `json:"status"`
		Message    string     `json:"message"`
		FinishedAt *time.Time `json:"finishedAt"`
	} `json:"lastRun"`
}

type session struct {
	ID     string `json:"id"`
	NodeID string `json:"nodeId"`
	Title  string `json:"title"`
	State  string `json:"state"`

	Unanswered string `json:"unanswered"`
}

func (s session) outcome(device string) string {
	if s.State == "idle" && s.Unanswered != "" {
		return join(" on ", "Stopped", device) + ", because nobody answered: " + s.Unanswered
	}
	return join(" on ", outcomes[s.State], device)
}

type approval struct {
	ID        string `json:"id"`
	SessionID string `json:"sessionId"`
	Tool      string `json:"tool"`
	Kind      string `json:"kind"`
}

func (a approval) waitsFor(computer string) string {
	switch a.Kind {
	case nodelink.AgentAsksQuestion:
		return cmp.Or(computer, "It") + " asks you something"
	case nodelink.AgentAsksPlan:
		return cmp.Or(computer, "It") + " has a plan for you to read"
	}
	if computer == "" {
		return "It wants to use " + a.Tool
	}
	return computer + " waits for your answer: " + a.Tool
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
		describe: func(ctx context.Context, items []notification) ([]piece, error) {
			foreign, err := fromOthers(ctx, r, items)
			if err != nil || len(foreign) == 0 {
				return nil, err
			}
			names, err := r.deviceNames(ctx)
			if err != nil {
				return nil, err
			}
			return each(foreign, func(item notification) piece {
				app := item.AppName
				if app == "" {
					app = item.AppID
				}
				source := join(": ", names[item.DeviceID], app)
				return piece{Message: Message{
					Title: source, Body: join(" · ", item.Title, item.Body), About: About{Category: "notification", NotificationID: item.ID},
				}, source: source, noun: "messages"}
			}), nil
		},
		usefulFor: aWeek,
	}
}

func (r *reader) notes() source {
	return &feed[note]{
		list: list[note](r.hub, "/notes", newestItems()),
		idOf: func(item note) string { return item.ID },
		describe: func(ctx context.Context, items []note) ([]piece, error) {
			foreign, err := fromOthers(ctx, r, items)
			if err != nil || len(foreign) == 0 {
				return nil, err
			}
			names := r.deviceNamesIfKnown(ctx)
			return each(foreign, func(item note) piece {
				return piece{Message: Message{
					Title: cmp.Or(names[item.DeviceID], firstLabel(item.DeviceName)), Body: item.Body, About: About{Category: "note", NoteID: item.ID},
				}}
			}), nil
		},
		usefulFor: aWeek,
	}
}

func (r *reader) files() source {
	return &feed[file]{
		list: fileList(r.hub, newestItems()),
		idOf: func(item file) string { return item.ID },
		describe: func(ctx context.Context, items []file) ([]piece, error) {
			foreign, err := fromOthers(ctx, r, items)
			if err != nil {
				return nil, err
			}
			toldByNode := r.nodeTellsFiles()
			foreign = slices.DeleteFunc(foreign, func(item file) bool {
				return item.RecipientID != "" && (item.RecipientID != r.ownID || toldByNode)
			})
			names := map[string]string{}
			if len(foreign) > mostSingly {
				if names, err = r.deviceNames(ctx); err != nil {
					return nil, err
				}
			}
			return each(foreign, func(item file) piece {
				source := cmp.Or(names[item.DeviceID], "New files")
				about := About{Category: "files"}
				if item.count == 0 {
					about.FileID = item.ID
				}
				message := Message{Title: cmp.Or(item.title, "New file"), Body: item.Name, About: about}
				return piece{Message: message, source: source, noun: "files", count: item.count}
			}), nil
		},
		usefulFor: aWeek,
	}
}

func (r *reader) arrivals() source {
	history := list[arrival](r.hub, "/file-arrivals", newestItems())
	return &feed[arrival]{
		list: func(ctx context.Context) (page[arrival], error) {
			listed, err := history(ctx)
			if errors.Is(err, node.ErrUnknownPath) {
				return page[arrival]{}, nil
			}
			return listed, err
		},
		idOf: func(item arrival) string { return item.ID },
		describe: func(ctx context.Context, items []arrival) ([]piece, error) {
			if r.nodeTellsFiles() {
				return nil, nil
			}
			if err := r.identify(ctx); err != nil {
				return nil, err
			}
			items = slices.DeleteFunc(items, func(item arrival) bool { return item.RecipientID != r.ownID || item.Way != "direct" })
			items = onceForEachGroup(items)
			if len(items) == 0 {
				return nil, nil
			}
			names := r.deviceNamesIfKnown(ctx)
			return each(items, func(item arrival) piece {
				sender, count, body := names[item.SenderID], 0, "It is on this computer now"
				if item.Group != nil && item.Group.Count > 1 {
					count = item.Group.Count
					body = fmt.Sprintf("%d files are on this computer now", count)
				}
				message := Message{Title: join(" from ", item.Name, sender), Body: body, About: About{Category: "received"}}
				return piece{Message: message, source: cmp.Or(sender, "New files"), noun: "files", count: count}
			}), nil
		},
		usefulFor: aWeek,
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
		describe: func(_ context.Context, items []job) ([]piece, error) {
			var pieces []piece
			for _, item := range items {
				if body := messageOf(item); body != "" {
					pieces = append(pieces, piece{Message: Message{Title: item.Name, Body: body, About: aboutJob(item)}})
				}
			}
			return pieces, nil
		},
		usefulFor: halfADay,
	}
}

func (r *reader) health() source {
	return &states[job]{
		list: list[job](r.hub, "/jobs", newestItems()),
		idOf: func(item job) string { return item.ID },
		stateOf: func(item job) string {
			if item.Healthy == nil {
				return ""
			}
			return strconv.FormatBool(*item.Healthy)
		},
		describe: func(_ context.Context, changed []job) ([]piece, error) {
			return each(changed, func(item job) piece {
				text := "Not healthy"
				if *item.Healthy {
					text = "Healthy again"
				}
				if item.LastRun != nil {
					text = join(": ", text, item.LastRun.Message)
				}
				return piece{Message: Message{Title: item.Name, Body: text, About: aboutJob(item)}, urgent: true}
			}), nil
		},
	}
}

func (r *reader) listSessions() func(context.Context) (page[session], error) {
	return list[session](r.hub, "/agent-sessions", url.Values{"limit": {recentSessions}, "order": {"updated"}})
}

func (r *reader) sessionsIfKnown(ctx context.Context) map[string]session {
	listed, err := r.listSessions()(ctx)
	if err != nil {
		return nil
	}
	known := map[string]session{}
	for _, one := range listed.Items {
		known[one.ID] = one
	}
	return known
}

func (r *reader) sessions() source {
	return &states[session]{
		list:    r.listSessions(),
		idOf:    func(item session) string { return item.ID },
		stateOf: func(item session) string { return item.State },
		describe: func(ctx context.Context, changed []session) ([]piece, error) {
			changed = slices.DeleteFunc(changed, func(item session) bool { return outcomes[item.State] == "" })
			if len(changed) == 0 {
				return nil, nil
			}
			names, err := r.deviceNames(ctx)
			if err != nil {
				return nil, err
			}
			return each(changed, func(item session) piece {
				text := item.outcome(names[item.NodeID])
				return piece{Message: Message{Title: item.Title, Body: text, About: About{Category: "agents", SessionID: item.ID}}}
			}), nil
		},
	}
}

func aboutJob(item job) About {
	return About{Category: "jobs", JobID: item.ID}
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
	pending := list[approval](r.hub, "/agent-approvals", query)
	return &feed[approval]{
		list: func(ctx context.Context) (page[approval], error) {
			listed, err := pending(ctx)
			if err == nil {
				r.waiting(len(listed.Items))
			}
			return listed, err
		},
		idOf: func(item approval) string { return item.ID },
		describe: func(ctx context.Context, items []approval) ([]piece, error) {
			if len(items) == 0 {
				return nil, nil
			}
			asking := r.sessionsIfKnown(ctx)
			names := r.deviceNamesIfKnown(ctx)
			return each(items, func(item approval) piece {
				from := asking[item.SessionID]
				return piece{urgent: true, Message: Message{
					Title: cmp.Or(from.Title, "An agent needs your approval"),
					Body:  item.waitsFor(names[from.NodeID]),
					About: About{Category: "agents", SessionID: item.SessionID, ApprovalID: item.ID},
				}}
			}), nil
		},
		repeats: true,
	}
}

func (r *reader) deviceNamesIfKnown(ctx context.Context) map[string]string {
	names, err := r.deviceNames(ctx)
	if err != nil {
		return nil
	}
	return names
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

func (r *reader) identify(ctx context.Context) error {
	if r.ownID != "" {
		return nil
	}
	var me sender
	if err := r.hub.Read(ctx, "/me", nil, &me); err != nil {
		return err
	}
	r.ownID = me.DeviceID
	return nil
}

func fromOthers[Item interface{ device() string }](ctx context.Context, r *reader, items []Item) ([]Item, error) {
	if err := r.identify(ctx); err != nil {
		return nil, err
	}
	var foreign []Item
	for _, item := range items {
		if item.device() != r.ownID {
			foreign = append(foreign, item)
		}
	}
	return foreign, nil
}

func each[Item, Made any](items []Item, describe func(Item) Made) []Made {
	made := make([]Made, 0, len(items))
	for _, item := range items {
		made = append(made, describe(item))
	}
	return made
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
