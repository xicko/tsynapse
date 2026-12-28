package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	outboxEvents = 10_000
	outboxBytes  = 16 << 20
	batchEvents  = 100
	batchBytes   = 128 << 10
	spentBytes   = 8 << 20

	confirmTimeout = 2 * time.Second

	spoolSuffix = ".jsonl"
)

type outbox struct {
	sessionID string
	folder    *os.Root
	name      string
	wake      func()
	logger    *slog.Logger

	mutex   sync.Mutex
	file    *os.File
	pending []entry
	bytes   int
	spent   int
	last    int64
	rested  int64
	room    chan struct{}
}

type entry struct {
	event nodelink.AgentEvent
	size  int
}

func openOutbox(folder *os.Root, sessionID string, wake func(), logger *slog.Logger) (*outbox, error) {
	name := sessionID + spoolSuffix
	file, err := folder.OpenFile(name, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open the events of a session: %w", err)
	}
	box := &outbox{sessionID: sessionID, folder: folder, name: name, wake: wake, logger: logger, file: file, room: make(chan struct{})}
	if err := box.load(); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return box, nil
}

func leftSessions(folder *os.Root) ([]string, error) {
	entries, err := fs.ReadDir(folder.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("list the events of earlier sessions: %w", err)
	}
	var sessions []string
	for _, entry := range entries {
		id, isSpool := strings.CutSuffix(entry.Name(), spoolSuffix)
		if !isSpool || uuid.Validate(id) != nil {
			continue
		}
		sessions = append(sessions, id)
	}
	return sessions, nil
}

func (o *outbox) load() error {
	reader := bufio.NewReader(o.file)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			break
		}
		var event nodelink.AgentEvent
		if json.Unmarshal(line, &event) != nil || event.Number <= o.last {
			break
		}
		o.pending = append(o.pending, entry{event: event, size: len(line)})
		o.bytes += len(line)
		o.last = event.Number
	}
	return o.rewrite()
}

func (o *outbox) startAfter(last int64) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.last, o.rested = max(o.last, last), 0
}

func (o *outbox) add(ctx context.Context, event nodelink.AgentEvent, always bool) int64 {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	for !always && (len(o.pending) >= outboxEvents || o.bytes >= outboxBytes) {
		room := o.room
		o.mutex.Unlock()
		select {
		case <-room:
		case <-ctx.Done():
		}
		o.mutex.Lock()
		if ctx.Err() != nil {
			return 0
		}
	}
	o.last++
	event.Number = o.last
	encoded, err := json.Marshal(event)
	if err != nil {
		o.last--
		return 0
	}
	encoded = append(encoded, '\n')
	if _, err := o.file.Write(encoded); err != nil {
		o.logger.Warn("an agent event is only in memory", "session", o.sessionID, "error", err)
	}
	o.pending = append(o.pending, entry{event: event, size: len(encoded)})
	o.bytes += len(encoded)
	if event.State == stateIdle {
		o.rested = event.Number
	}
	o.wake()
	return event.Number
}

func (o *outbox) batch() []nodelink.AgentEvent {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	var events []nodelink.AgentEvent
	size := 0
	for _, waiting := range o.pending {
		if len(events) > 0 && (len(events) == batchEvents || size+waiting.size > batchBytes) {
			break
		}
		size += waiting.size
		events = append(events, waiting.event)
	}
	return events
}

func (o *outbox) confirm(last int64) error {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	confirmed := 0
	for confirmed < len(o.pending) && o.pending[confirmed].event.Number <= last {
		o.bytes -= o.pending[confirmed].size
		o.spent += o.pending[confirmed].size
		confirmed++
	}
	o.pending = append([]entry(nil), o.pending[confirmed:]...)
	if confirmed > 0 {
		close(o.room)
		o.room = make(chan struct{})
	}
	skipped := len(o.pending) > 0 && o.pending[0].event.Number > last+1
	if skipped {
		o.renumber(last)
	}
	if len(o.pending) == 0 && o.spent > 0 {
		return o.empty()
	}
	if skipped || o.spent >= spentBytes {
		return o.rewrite()
	}
	return nil
}

func (o *outbox) waitUntilConfirmed(ctx context.Context, number int64) {
	ctx, cancel := within(ctx, confirmTimeout)
	defer cancel()
	o.mutex.Lock()
	defer o.mutex.Unlock()
	for ctx.Err() == nil && len(o.pending) > 0 && o.pending[0].event.Number <= number {
		confirmed := o.room
		o.mutex.Unlock()
		select {
		case <-confirmed:
		case <-ctx.Done():
		}
		o.mutex.Lock()
	}
}

func (o *outbox) lastNumber() int64 {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return o.last
}

func (o *outbox) empty() error {
	if err := o.file.Truncate(0); err != nil {
		return fmt.Errorf("empty the events of a session: %w", err)
	}
	o.spent = 0
	return nil
}

func (o *outbox) renumber(last int64) {
	rested := min(o.rested, last)
	for index := range o.pending {
		last++
		if o.pending[index].event.Number == o.rested {
			rested = last
		}
		o.pending[index].event.Number = last
	}
	o.last, o.rested = last, rested
}

func (o *outbox) hasRestedSince(number int64) bool {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return o.rested > number
}

func (o *outbox) rewrite() error {
	var kept bytes.Buffer
	for _, waiting := range o.pending {
		encoded, err := json.Marshal(waiting.event)
		if err != nil {
			return fmt.Errorf("encode an agent event: %w", err)
		}
		kept.Write(append(encoded, '\n'))
	}
	replacement := o.name + ".new"
	if err := o.folder.WriteFile(replacement, kept.Bytes(), 0o600); err != nil {
		return fmt.Errorf("write the events of a session: %w", err)
	}
	_ = o.file.Close()
	renameErr := o.folder.Rename(replacement, o.name)
	file, err := o.folder.OpenFile(o.name, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
	if err := errors.Join(renameErr, err); err != nil {
		return fmt.Errorf("replace the events of a session: %w", err)
	}
	o.file = file
	o.spent = 0
	return nil
}

func (o *outbox) forget() {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.pending = nil
	o.bytes = 0
	close(o.room)
	o.room = make(chan struct{})
	if err := o.empty(); err != nil {
		o.logger.Warn("tidy the events of a session", "session", o.sessionID, "error", err)
	}
}

func (o *outbox) isEmpty() bool {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return len(o.pending) == 0
}

func (o *outbox) close() {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	_ = o.file.Close()
}

func (o *outbox) remove() {
	o.close()
	if err := o.folder.Remove(o.name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		o.logger.Warn("remove the events of a session", "session", o.sessionID, "error", err)
	}
}
