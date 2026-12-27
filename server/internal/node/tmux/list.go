package tmux

import (
	"context"
	"crypto/rand"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Session struct {
	ID        string
	Name      string
	CreatedAt time.Time
	ActiveAt  time.Time
	Windows   []Window
	Clients   []Client

	version string
}

type Window struct {
	ID       string
	Name     string
	IsActive bool
	Panes    []Pane
}

type Pane struct {
	IsActive  bool
	Running   string
	Directory string
	Title     string
	Agent     string
}

type Client struct {
	Process     int
	SessionID   string
	name        string
	ignoresSize bool
}

var (
	paneFields = []string{
		"pid", "start_time", "version", "session_id", "session_name", "session_created", "session_activity",
		"window_id", "window_name", "window_active", "window_activity",
		"pane_active", "pane_dead", "pane_pid", "pane_current_command", "pane_current_path", "pane_title",
	}
	clientFields = []string{"pid", "start_time", "session_id", "client_pid", "client_name", "client_flags"}
)

func (s Server) List(ctx context.Context) ([]Session, error) {
	marks := newMarks()
	output, err := s.run(ctx,
		"list-panes", "-a", "-F", marks.format("pane", paneFields), ";",
		"list-clients", "-F", marks.format("client", clientFields))
	if err != nil {
		return nil, err
	}
	var sessions []*Session
	for _, record := range marks.records(output, "pane", paneFields) {
		sessions = addPane(sessions, record)
	}
	for _, record := range marks.records(output, "client", clientFields) {
		for _, known := range sessions {
			if seen := clientOf(record); known.ID == seen.SessionID {
				known.Clients = append(known.Clients, seen)
			}
		}
	}
	listed := make([]Session, 0, len(sessions))
	for _, known := range sessions {
		listed = append(listed, *known)
	}
	return listed, nil
}

func addPane(sessions []*Session, pane record) []*Session {
	id := sessionID(pane)
	place := slices.IndexFunc(sessions, func(known *Session) bool { return known.ID == id })
	if place < 0 {
		place = len(sessions)
		sessions = append(sessions, &Session{
			ID:        id,
			Name:      pane["session_name"],
			CreatedAt: pane.time("session_created"),
			ActiveAt:  pane.time("session_activity"),
			version:   pane["version"],
		})
	}
	session := sessions[place]
	if active := pane.time("window_activity"); active.After(session.ActiveAt) {
		session.ActiveAt = active
	}
	windowID := strings.TrimPrefix(pane["window_id"], windowMark)
	if last := len(session.Windows) - 1; last < 0 || session.Windows[last].ID != windowID {
		session.Windows = append(session.Windows, Window{ID: windowID, Name: pane["window_name"], IsActive: pane.is("window_active")})
	}
	window := &session.Windows[len(session.Windows)-1]
	window.Panes = append(window.Panes, paneOf(pane))
	return sessions
}

func paneOf(pane record) Pane {
	shown := Pane{
		IsActive:  pane.is("pane_active"),
		Directory: pane["pane_current_path"],
		Title:     pane["pane_title"],
	}
	if pane.is("pane_dead") {
		return shown
	}
	shown.Agent = agentIn(foreground(pane.number("pane_pid")))
	shown.Running = pane["pane_current_command"]
	if shown.Agent != "" {
		shown.Running = shown.Agent
	}
	return shown
}

func clientOf(client record) Client {
	return Client{
		Process:     client.number("client_pid"),
		SessionID:   sessionID(client),
		name:        client["client_name"],
		ignoresSize: slices.Contains(strings.Split(client["client_flags"], ","), ignoreSize),
	}
}

func sessionID(of record) string {
	return of["pid"] + "-" + of["start_time"] + "-" + strings.TrimPrefix(of["session_id"], sessionMark)
}

type marks struct {
	record string
	field  string
}

func newMarks() marks {
	return marks{record: "<" + rand.Text() + ">", field: "<" + rand.Text() + ">"}
}

func (m marks) format(kind string, fields []string) string {
	var format strings.Builder
	format.WriteString(m.record + kind)
	for _, field := range fields {
		format.WriteString(m.field + "#{" + field + "}")
	}
	return format.String()
}

func (m marks) records(output, kind string, fields []string) []record {
	var records []record
	for printed := range strings.SplitSeq(output, m.record) {
		values := strings.Split(strings.TrimSuffix(printed, "\n"), m.field)
		if values[0] != kind || len(values) != len(fields)+1 {
			continue
		}
		read := record{}
		for place, field := range fields {
			read[field] = values[place+1]
		}
		records = append(records, read)
	}
	return records
}

type record map[string]string

func (r record) is(field string) bool {
	return r[field] == "1"
}

func (r record) number(field string) int {
	number, err := strconv.Atoi(r[field])
	if err != nil {
		return 0
	}
	return number
}

func (r record) time(field string) time.Time {
	seconds, err := strconv.ParseInt(r[field], 10, 64)
	if err != nil {
		return time.Time{}
	}
	return time.Unix(seconds, 0).UTC()
}

func (s Server) Find(ctx context.Context, id string) (Session, error) {
	sessions, err := s.List(ctx)
	if err != nil {
		return Session{}, err
	}
	for _, known := range sessions {
		if known.ID == id {
			return known, nil
		}
	}
	return Session{}, fmt.Errorf("look for a session: %w", ErrGone)
}
