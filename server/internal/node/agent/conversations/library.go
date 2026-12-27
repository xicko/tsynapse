package conversations

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	startsWithin = 4 << 20
	endsWithin   = 256 << 10
)

type Library struct {
	home        func(provider string) (string, error)
	isForAgents func(folder string) bool
}

func NewLibrary(home func(provider string) (string, error), isForAgents func(folder string) bool) *Library {
	return &Library{home: home, isForAgents: isForAgents}
}

func (l *Library) files() ([]kept, error) {
	var all []kept
	var failures []error
	for provider, known := range formats {
		home, err := l.home(provider)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		files, err := known.files(home)
		if err != nil {
			failures = append(failures, err)
		}
		for _, file := range files {
			file.provider = provider
			all = append(all, file)
		}
	}
	return newestFirst(all), errors.Join(failures...)
}

type facts struct {
	title     string
	isChosen  bool
	prompt    string
	folder    string
	startedAt time.Time
	isHelper  bool
}

func (f *facts) areKnown() bool {
	return f.folder != "" && !f.startedAt.IsZero() && f.prompt != ""
}

func (f *facts) learn(read entry) {
	f.isHelper = f.isHelper || read.isHelper
	if f.folder == "" {
		f.folder = read.folder
	}
	if f.startedAt.IsZero() {
		f.startedAt = read.at
	}
	if f.prompt == "" && read.kind == nodelink.SaidByPerson {
		f.prompt = titleFrom(read.text)
	}
	if read.title != "" && (read.isChosen || !f.isChosen) {
		f.title, f.isChosen = titleFrom(read.title), read.isChosen
	}
}

func (f *facts) describe(file kept) nodelink.AgentKeptConversation {
	described := nodelink.AgentKeptConversation{
		Provider: file.provider, Conversation: file.id, Title: f.prompt, Directory: f.folder,
		StartedAt: f.startedAt.UTC(), ChangedAt: file.changedAt.UTC(),
	}
	if f.title != "" {
		described.Title = f.title
	}
	if file.name != "" {
		described.Title = titleFrom(file.name)
	}
	return described
}

func factsOf(ctx context.Context, file kept) (facts, error) {
	var known facts
	form := formats[file.provider]
	source, err := open(file, 0)
	if err != nil {
		return known, err
	}
	defer func() { _ = source.Close() }()
	err = newLines(io.LimitReader(source, startsWithin), 0, form.skips).each(ctx, func(_ int64, line []byte) bool {
		known.learn(form.read(line))
		return !known.areKnown() && !known.isHelper
	})
	if err != nil {
		return known, err
	}
	end := max(0, file.size-endsWithin)
	if _, err := source.Seek(end, io.SeekStart); err != nil {
		return known, err
	}
	return known, newLines(source, end, form.skips).each(ctx, func(_ int64, line []byte) bool {
		if form.names(line) {
			known.learn(form.read(line))
		}
		return true
	})
}
