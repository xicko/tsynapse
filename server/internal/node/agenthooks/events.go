package agenthooks

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/secrecy"
)

const (
	eventNews   = "Notification"
	eventFailed = "StopFailure"
	eventPrompt = "UserPromptSubmit"
	eventEnd    = "SessionEnd"

	eventAsked       = "PermissionRequest"
	eventStopped     = "Stop"
	eventInterrupted = "Interrupt"

	needsYes      = "permission_prompt"
	restsUnread   = "idle_prompt"
	needsForm     = "elicitation_dialog"
	needsPage     = "elicitation_url_dialog"
	newsThatCount = needsYes + "|" + restsUnread + "|" + needsForm + "|" + needsPage

	longestTitle = 200

	afterQuestion = 6 * time.Second
	afterAnswer   = time.Minute
)

type State string

const (
	Waits  State = "waits"
	Done   State = "done"
	Failed State = "failed"
	GoesOn State = "goesOn"
)

var errNoEvent = errors.New("this is no event of a hook")

type Told struct {
	Program    string
	ID         string
	State      State
	Title      string
	Folder     string
	Transcript string
	Unless     time.Duration
	IsHurried  bool
}

func Read(program string, input io.Reader) (Told, error) {
	var event struct {
		Name       string `json:"hook_event_name"`
		Session    string `json:"session_id"`
		Title      string `json:"session_title"`
		Folder     string `json:"cwd"`
		Transcript string `json:"transcript_path"`
		News       string `json:"notification_type"`
		Helper     string `json:"agent_id"`
	}
	if err := json.NewDecoder(io.LimitReader(input, mostAtOnce)).Decode(&event); err != nil {
		return Told{}, fmt.Errorf("%w: %w", errNoEvent, err)
	}
	if uuid.Validate(event.Session) != nil {
		return Told{}, errNoEvent
	}
	told := Told{Program: program, ID: event.Session, Folder: event.Folder, Transcript: event.Transcript}
	if title := strings.TrimSpace(event.Title); program != Codex && secrecy.Guess(title) == secrecy.Nothing {
		told.Title = shortened(title)
	}
	switch event.Name {
	case eventNews:
		told.State = Waits
		if event.News == restsUnread {
			told.State = Done
		}
	case eventFailed:
		if event.Helper == "" {
			told.State = Failed
		}
	case eventAsked:
		told.State, told.Unless = Waits, afterQuestion
	case eventStopped:
		if program == Codex && event.Helper == "" {
			told.State, told.Unless = Done, afterAnswer
		}
	case eventPrompt:
		told.State = GoesOn
	case eventInterrupted, eventEnd:
		told.State, told.IsHurried = GoesOn, true
	}
	return told, nil
}

func (t Told) Project() string {
	if t.Folder == "" {
		return ""
	}
	return filepath.Base(t.Folder)
}

func shortened(text string) string {
	letters := []rune(text)
	return string(letters[:min(len(letters), longestTitle)])
}
