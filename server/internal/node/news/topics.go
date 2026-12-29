package news

import (
	"cmp"
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/secrecy"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	aWeek          = 7 * 24 * time.Hour
	codeUsefulFor  = 10 * time.Minute
	recentSessions = "20"

	notificationMark = "notification:"
	approvalMark     = "approval:"
	arrivalMark      = "arrival:"

	goesOnAfterRestart = "restart"
	goesOnAfterLimit   = "limit"
)

const (
	stateIdle   = "idle"
	stateFailed = "failed"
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

	DismissedAt *time.Time `json:"dismissedAt"`
	Silent      bool       `json:"silent"`
	Code        string     `json:"code"`
	PostedAt    time.Time  `json:"postedAt"`

	ChatID string `json:"chatId"`
	CopyOf string `json:"copyOf"`
	AlsoOn []struct {
		ID     string `json:"id"`
		Silent bool   `json:"silent"`
	} `json:"alsoOn"`
}

func (n notification) chat() *chat {
	if n.ChatID == "" {
		return nil
	}
	line := chatLine{mark: mark{name: notificationMark + n.ID}, sender: n.Title, text: n.Body}
	return &chat{name: notificationMark + n.ChatID, arrived: []chatLine{line}}
}

func (n notification) code() *Code {
	left := codeUsefulFor - clock.Since(n.PostedAt)
	if n.Code == "" || left <= 0 {
		return nil
	}
	return &Code{Text: n.Code, SecondsLeft: int(min(left, codeUsefulFor).Seconds()) + 1}
}

func (n notification) isShownAlready() bool {
	for _, other := range n.AlsoOn {
		if other.ID == n.CopyOf {
			return !other.Silent
		}
	}
	return false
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
	title       wording.Text
	count       int
	groupID     string
}

func (f file) mark() mark {
	if f.groupID != "" {
		return mark{name: "group:" + f.groupID}
	}
	return mark{name: "file:" + f.ID}
}

type arrival struct {
	ID          string `json:"id"`
	SenderID    string `json:"senderId"`
	RecipientID string `json:"recipientId"`
	Name        string `json:"name"`
	Way         string `json:"way"`

	Group *arrivedGroup `json:"group"`
}

type session struct {
	ID     string `json:"id"`
	NodeID string `json:"nodeId"`
	Title  string `json:"title"`
	State  string `json:"state"`

	Unanswered   string    `json:"unanswered"`
	Continues    string    `json:"continues"`
	LastSequence int64     `json:"lastSequence"`
	SeenThrough  int64     `json:"seenThrough"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func (s session) standing() standing {
	if !s.isOver() {
		return standing{State: s.State}
	}
	return standing{
		State:   s.State,
		Through: s.LastSequence,
		at:      s.UpdatedAt,
		isRead:  s.LastSequence > 0 && s.SeenThrough >= s.LastSequence,
		goesOn:  s.Continues == goesOnAfterRestart,
	}
}

func (s session) isOver() bool {
	return s.State == stateIdle || s.State == stateFailed
}

func (s session) outcome(device string) wording.Text {
	isKnown := device != ""
	switch {
	case s.Continues == goesOnAfterLimit && isKnown:
		return wording.Say("Waits on %s, because the usage limit is reached. It continues by itself", device)
	case s.Continues == goesOnAfterLimit:
		return wording.Say("Waits, because the usage limit is reached. It continues by itself")
	case s.State == stateIdle && s.Unanswered != "" && isKnown:
		return wording.Say("Stopped on %s, because nobody answered: %s", device, s.Unanswered)
	case s.State == stateIdle && s.Unanswered != "":
		return wording.Say("Stopped, because nobody answered: %s", s.Unanswered)
	case s.State == stateIdle && isKnown:
		return wording.Say("Finished on %s", device)
	case s.State == stateIdle:
		return wording.Say("Finished")
	case isKnown:
		return wording.Say("Failed on %s", device)
	default:
		return wording.Say("Failed")
	}
}

type approval struct {
	ID        string `json:"id"`
	SessionID string `json:"sessionId"`
	Tool      string `json:"tool"`
	Kind      string `json:"kind"`
}

func (a approval) waitsFor(computer string) wording.Text {
	isKnown := computer != ""
	switch {
	case a.Kind == nodelink.AgentAsksQuestion && isKnown:
		return wording.Say("%s asks you something", computer)
	case a.Kind == nodelink.AgentAsksQuestion:
		return wording.Say("It asks you something")
	case a.Kind == nodelink.AgentAsksPlan && isKnown:
		return wording.Say("%s has a plan for you to read", computer)
	case a.Kind == nodelink.AgentAsksPlan:
		return wording.Say("It has a plan for you to read")
	case isKnown:
		return wording.Say("%s waits for your answer: %s", computer, a.Tool)
	default:
		return wording.Say("It wants to use %s", a.Tool)
	}
}

type device struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
}

func newestItems() url.Values {
	return url.Values{"limit": {newest}}
}

func (r *reader) notifications() source {
	newestOnes := newestNotifications(r.hub)
	return &feed[notification]{
		list: func(ctx context.Context) (page[notification], error) {
			listed, err := newestOnes(ctx)
			r.dismiss(dismissedAmong(listed.Items))
			return listed, err
		},
		idOf: func(item notification) string { return item.ID },
		describe: func(ctx context.Context, items []notification) ([]piece, error) {
			audible := slices.DeleteFunc(slices.Clone(items), func(item notification) bool { return item.Silent || item.isShownAlready() })
			foreign, err := fromOthers(ctx, r, audible)
			if err != nil || len(foreign) == 0 {
				return nil, err
			}
			names, err := r.names.read(ctx)
			if err != nil {
				return nil, err
			}
			return each(foreign, func(item notification) piece {
				app := item.AppName
				if app == "" {
					app = item.AppID
				}
				source := join(": ", names[item.DeviceID], app)
				if code := item.code(); code != nil {
					return piece{urgent: true, mark: mark{name: notificationMark + item.ID}, Message: Message{
						Title: secrecy.Spaced(code.Text) + " · " + cmp.Or(item.Title, app), Body: join(" · ", item.Body, source), About: About{Category: "notification", NotificationID: item.ID}, Code: code,
					}}
				}
				return piece{Message: Message{
					Title: source, Body: join(" · ", item.Title, item.Body), About: About{Category: "notification", NotificationID: item.ID},
				}, mark: mark{name: notificationMark + item.ID}, source: source, chat: item.chat()}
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
					Title: cmp.Or(names[item.DeviceID], firstLabel(item.DeviceName), say(ctx, wording.Say("Unknown device"))), Body: item.Body, About: About{Category: "note", NoteID: item.ID},
				}, mark: mark{name: noteMark + item.ID}}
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
				if names, err = r.names.read(ctx); err != nil {
					return nil, err
				}
			}
			return each(foreign, func(item file) piece {
				source := cmp.Or(names[item.DeviceID], say(ctx, wording.Say("New files")))
				about := About{Category: "files", GroupID: item.groupID}
				if item.groupID == "" {
					about.FileID = item.ID
				}
				message := Message{Title: cmp.Or(say(ctx, item.title), say(ctx, wording.Say("New file"))), Body: item.Name, About: about}
				return piece{Message: message, mark: item.mark(), source: source, isFile: true, count: item.count}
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
				sender, count, body := names[item.SenderID], 0, wording.Say("It is on this computer now")
				if item.Group != nil && item.Group.Count > 1 {
					count = item.Group.Count
					body = wording.Say("%d files are on this computer now", count)
				}
				title := item.Name
				if sender != "" {
					title = say(ctx, wording.Say("%s from %s", item.Name, sender))
				}
				message := Message{Title: title, Body: say(ctx, body), About: About{Category: "received"}}
				return piece{Message: message, mark: mark{name: arrivalMark + item.ID}, source: cmp.Or(sender, say(ctx, wording.Say("New files"))), isFile: true, count: count}
			}), nil
		},
		usefulFor: aWeek,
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
		list:       r.listSessions(),
		idOf:       func(item session) string { return item.ID },
		standingOf: session.standing,
		describe: func(ctx context.Context, changed []session) ([]piece, error) {
			changed = slices.DeleteFunc(changed, func(item session) bool { return !item.isOver() })
			if len(changed) == 0 {
				return nil, nil
			}
			slices.SortStableFunc(changed, failedFirst)
			names, err := r.names.read(ctx)
			if err != nil {
				return nil, err
			}
			return each(changed, func(item session) piece {
				text := say(ctx, item.outcome(names[item.NodeID]))
				return piece{
					Message: Message{Title: item.Title, Body: text, About: About{Category: "agents", SessionID: item.ID}},
					mark:    mark{name: "session:" + item.ID, at: item.UpdatedAt},
				}
			}), nil
		},
		usefulFor: aWeek,
		missedBy:  wording.Say("Your agents"),
	}
}

func failedFirst(one, other session) int {
	switch one.State {
	case other.State:
		return 0
	case stateFailed:
		return -1
	default:
		return 1
	}
}

func dismissedAmong(items []notification) []withdrawal {
	var dismissed []withdrawal
	for _, item := range items {
		if item.DismissedAt != nil {
			dismissed = append(dismissed, withdrawal{Key: notificationMark + item.ID, WithdrawnAt: *item.DismissedAt})
		}
	}
	return dismissed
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
				return piece{urgent: true, mark: mark{name: approvalMark + item.ID}, Message: Message{
					Title: cmp.Or(from.Title, say(ctx, wording.Say("An agent asks for your permission"))),
					Body:  say(ctx, item.waitsFor(names[from.NodeID])),
					About: About{Category: "agents", SessionID: item.SessionID, ApprovalID: item.ID},
				}}
			}), nil
		},
		repeats: true,
	}
}

func (r *reader) deviceNamesIfKnown(ctx context.Context) map[string]string {
	names, err := r.names.read(ctx)
	if err != nil {
		return nil
	}
	return names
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
	return label
}
