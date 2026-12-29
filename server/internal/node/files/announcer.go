package files

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/gathering"
)

const (
	toldSingly  = 3
	namedInSum  = 3
	settleTime  = 2 * time.Second
	longestWait = 30 * time.Second

	missingAfter = 10 * time.Minute
	longestGroup = 30 * 24 * time.Hour
)

type about struct {
	Category string `json:"category"`
}

type message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	About about  `json:"about"`
}

var receivedFiles = about{Category: "received"}

type arrived struct {
	name       string
	senderID   string
	senderName string
	files      int
	expected   int
}

type announcer struct {
	output   io.Writer
	place    string
	logger   *slog.Logger
	gatherer *gathering.Gatherer[[]arrived]
	groups   *gathering.Gatherer[arrived]
}

func newAnnouncer(output io.Writer, directory string, logger *slog.Logger) *announcer {
	made := &announcer{output: output, place: fmt.Sprintf("In the folder %q", filepath.Base(directory)), logger: logger}
	made.gatherer = gathering.New(gathering.Pace{Longest: longestWait}, func(_ string, files *[]arrived) {
		made.tell(*files)
		*files = nil
	})
	made.groups = gathering.New(gathering.Pace{Longest: longestGroup}, func(_ string, group *arrived) {
		if group.files > 0 {
			made.add(*group)
		}
		*group = arrived{}
	})
	return made
}

func (a *announcer) addFile(stored *ledger, place *placement, file arrived) {
	if a.output == nil {
		return
	}
	if place == nil {
		a.add(file)
		return
	}
	file.name, file.expected, file.files = place.name, place.count, stored.arrivedIn(place.key)
	a.groups.Add(place.key, func(group *arrived) time.Duration {
		*group = file
		if file.files >= file.expected {
			return 0
		}
		return missingAfter
	})
}

func (a *announcer) withdraw(groupKey string) {
	a.groups.Amend(groupKey, func(group *arrived) { *group = arrived{} })
}

func (a *announcer) add(file arrived) {
	if a.output == nil {
		return
	}
	a.gatherer.Add("", func(files *[]arrived) time.Duration {
		*files = append(*files, file)
		return settleTime
	})
}

func (a *announcer) close() {
	a.groups.End()
	a.gatherer.End()
}

func (a *announcer) tell(files []arrived) {
	for _, message := range a.messagesFor(files) {
		if err := json.NewEncoder(a.output).Encode(message); err != nil {
			a.logger.Warn("tell the owner about a file", "error", err)
			return
		}
	}
}

func (a *announcer) messagesFor(files []arrived) []message {
	if len(files) > toldSingly {
		return []message{a.sumOf(files)}
	}
	messages := make([]message, 0, len(files))
	for _, file := range files {
		messages = append(messages, message{Title: from(file.name, file.senderName), Body: file.amount() + a.place, About: receivedFiles})
	}
	return messages
}

func (a *announcer) sumOf(files []arrived) message {
	var names []string
	sender, count := files[0], 0
	for _, file := range files {
		count += max(1, file.files)
		if len(names) < namedInSum {
			names = append(names, file.name)
		}
		if file.senderID != sender.senderID {
			sender = arrived{}
		}
	}
	return message{
		Title: from(fmt.Sprintf("%d new files", count), sender.senderName),
		Body:  fmt.Sprintf("%s and %d more. %s", strings.Join(names, ", "), len(files)-len(names), a.place),
		About: receivedFiles,
	}
}

func (f arrived) amount() string {
	switch {
	case f.expected == 0:
		return ""
	case f.files < f.expected:
		return fmt.Sprintf("%d of %d files. ", f.files, f.expected)
	case f.files == 1:
		return "1 file. "
	default:
		return fmt.Sprintf("%d files. ", f.files)
	}
}

func from(what, sender string) string {
	if sender == "" {
		return what
	}
	return what + " from " + sender
}
