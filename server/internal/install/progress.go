package install

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/logfile"
)

const (
	MessageStopped = "the node stopped"

	messageLinked   = "linked to the hub"
	messageLinkDown = "the hub link is down"
	messageOff      = "a capability is off"
	messageOn       = "a capability is on again"
	messageWaiting  = "another node of this computer is running"
	progressPause   = 200 * time.Millisecond
	silentNode      = "it wrote nothing to its log"
	longestLogLine  = 1 << 20
)

var progressMessages = []string{messageLinked, messageLinkDown, messageOff, messageOn, messageWaiting, MessageStopped}

type progressHandler struct {
	slog.Handler
	level slog.Level
}

func NewProgressHandler(output io.Writer, level slog.Level) slog.Handler {
	lowest := min(level, slog.LevelInfo)
	return progressHandler{Handler: logfile.NewHandler(output, lowest), level: level}
}

func (h progressHandler) Handle(ctx context.Context, record slog.Record) error {
	if record.Level < h.level && !slices.Contains(progressMessages, record.Message) {
		return nil
	}
	return h.Handler.Handle(ctx, record)
}

func (h progressHandler) WithAttrs(attributes []slog.Attr) slog.Handler {
	return progressHandler{Handler: h.Handler.WithAttrs(attributes), level: h.level}
}

func (h progressHandler) WithGroup(name string) slog.Handler {
	return progressHandler{Handler: h.Handler.WithGroup(name), level: h.level}
}

type logEntry struct {
	Time       time.Time `json:"time"`
	Message    string    `json:"msg"`
	Reason     string    `json:"reason"`
	Capability string    `json:"capability"`
}

type progress struct {
	linked  bool
	reason  string
	missing []logEntry
}

func (c Computer) waitForLink(ctx context.Context, log string, started time.Time) progress {
	ctx, cancel := context.WithTimeout(ctx, c.patience)
	defer cancel()
	for {
		seen := readProgress(log, started)
		if seen.linked {
			return seen
		}
		select {
		case <-ctx.Done():
			return seen
		case <-time.After(progressPause):
		}
	}
}

func readProgress(path string, since time.Time) progress {
	seen := progress{reason: silentNode}
	file, err := openFile(path)
	if err != nil {
		return seen
	}
	defer func() { _ = file.Close() }()
	lines := bufio.NewScanner(file)
	lines.Buffer(nil, longestLogLine)
	for lines.Scan() {
		var entry logEntry
		if json.Unmarshal(lines.Bytes(), &entry) != nil || entry.Time.Before(since) {
			continue
		}
		switch entry.Message {
		case messageLinked:
			seen.linked = true
		case messageLinkDown, MessageStopped:
			seen.linked, seen.reason = false, entry.Reason
		case messageWaiting:
			seen.linked, seen.reason = false, "it waits until the other node of this computer stops"
		case messageOff:
			seen.found(entry.Capability)
			seen.missing = append(seen.missing, entry)
		case messageOn:
			seen.found(entry.Capability)
		}
	}
	return seen
}

func (p *progress) found(capability string) {
	p.missing = slices.DeleteFunc(p.missing, func(off logEntry) bool { return off.Capability == capability })
}
