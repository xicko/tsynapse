package logins

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"
)

const journalLimit = 30 * time.Second

var (
	errNoJournal     = errors.New("this computer keeps no system journal")
	errSilentJournal = fmt.Errorf("the system journal gave no answer within %v", journalLimit)
)

var asLines = []string{"--system", "--quiet", "--no-pager", "--output=json", "--output-fields=MESSAGE,SYSLOG_RAW"}

type journal struct {
	read    reader
	found   *failures
	isThere bool
	cursor  string
	since   time.Time
}

type entry struct {
	Cursor  string `json:"__CURSOR"`
	Micros  string `json:"__REALTIME_TIMESTAMP"`
	Message any    `json:"MESSAGE"`

	BeforeTrim json.RawMessage `json:"SYSLOG_RAW"`
}

func (j *journal) look(ctx context.Context) error {
	if !j.isThere {
		if err := j.ask(ctx, func([]byte) { j.isThere = true }, "--lines=1"); err != nil {
			return err
		}
		if !j.isThere {
			return errNoJournal
		}
	}
	place := "--after-cursor=" + j.cursor
	if j.cursor == "" {
		place = "--since=@" + strconv.FormatInt(j.since.Unix(), 10)
	}
	err := j.ask(ctx, j.take, place, "_UID=0", "_COMM=sshd", "+", "_UID=0", "_COMM=sshd-session")
	if err != nil {
		j.isThere, j.cursor = false, ""
	}
	return err
}

func (j *journal) ask(ctx context.Context, each func(line []byte), wanted ...string) error {
	arguments := slices.Concat(asLines, wanted)
	limited, cancel := context.WithTimeoutCause(ctx, journalLimit, errSilentJournal)
	defer cancel()
	err := j.read(limited, arguments, each)
	if limited.Err() != nil {
		return context.Cause(limited)
	}
	if err != nil {
		return fmt.Errorf("read the journal: %w", err)
	}
	return nil
}

func (j *journal) take(line []byte) {
	var read entry
	if err := json.Unmarshal(line, &read); err != nil {
		return
	}
	micros, err := strconv.ParseInt(read.Micros, 10, 64)
	if err != nil {
		return
	}
	at := time.UnixMicro(micros).UTC()
	if j.cursor == "" && at.Before(j.since) {
		return
	}
	j.cursor, j.since = read.Cursor, at.Add(time.Microsecond)
	message, _ := read.Message.(string)
	if seen, isFailure := failureIn(message, len(read.BeforeTrim) > 0); isFailure {
		j.found.add(seen, at)
	}
}
