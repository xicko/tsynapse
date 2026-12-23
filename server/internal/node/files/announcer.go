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
}

type announcer struct {
	output   io.Writer
	place    string
	logger   *slog.Logger
	gatherer *gathering.Gatherer[[]arrived]
}

func newAnnouncer(output io.Writer, directory string, logger *slog.Logger) *announcer {
	made := &announcer{output: output, place: fmt.Sprintf("In the folder %q", filepath.Base(directory)), logger: logger}
	made.gatherer = gathering.New(gathering.Pace{Longest: longestWait}, func(_ string, files *[]arrived) {
		made.tell(*files)
		*files = nil
	})
	return made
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
		messages = append(messages, message{Title: from(file.name, file.senderName), Body: a.place, About: receivedFiles})
	}
	return messages
}

func (a *announcer) sumOf(files []arrived) message {
	var names []string
	sender := files[0]
	for _, file := range files {
		if len(names) < namedInSum {
			names = append(names, file.name)
		}
		if file.senderID != sender.senderID {
			sender = arrived{}
		}
	}
	return message{
		Title: from(fmt.Sprintf("%d new files", len(files)), sender.senderName),
		Body:  fmt.Sprintf("%s and %d more. %s", strings.Join(names, ", "), len(files)-len(names), a.place),
		About: receivedFiles,
	}
}

func from(what, sender string) string {
	if sender == "" {
		return what
	}
	return what + " from " + sender
}
