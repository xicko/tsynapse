package install

import (
	"bufio"
	"context"
	"encoding/json"
	"time"
)

const (
	messageLinked   = "linked to the hub"
	messageLinkDown = "the hub link is down"
	messageOff      = "a capability is off"
	messageStopped  = "the node stopped"
	progressPause   = 200 * time.Millisecond
	silentNode      = "it wrote nothing to its log"
	longestLogLine  = 1 << 20
)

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

func (c Computer) waitForLink(ctx context.Context, started time.Time) progress {
	ctx, cancel := context.WithTimeout(ctx, c.patience)
	defer cancel()
	for {
		seen := readProgress(c.logFile(), started)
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
		case messageLinkDown, messageStopped:
			seen.linked, seen.reason = false, entry.Reason
		case messageOff:
			seen.missing = append(seen.missing, entry)
		}
	}
	return seen
}
