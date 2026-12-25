package tokens

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	remembered = time.Hour
	readAtOnce = 256 << 10
)

type kind struct {
	files func(ctx context.Context, home string, wanted nodelink.AgentConversation) ([]string, error)
	read  func(line []byte, wanted nodelink.AgentConversation) (request, bool)
}

var kinds = map[string]kind{
	"claude": {files: claudeFiles, read: claudeRequest},
	"codex":  {files: codexFiles, read: codexRequest},
}

type Book struct {
	home func(provider string) (string, error)

	mutex sync.Mutex
	pages map[string]*page
}

type page struct {
	through  map[string]int64
	requests map[string]request
	asked    time.Time
}

func NewBook(home func(provider string) (string, error)) *Book {
	return &Book{home: home, pages: map[string]*page{}}
}

func (b *Book) Count(ctx context.Context, wanted nodelink.AgentConversation) (spans []nodelink.AgentTokensInSpan, isKept bool, err error) {
	known, isKnown := kinds[wanted.Provider]
	if !isKnown {
		return nil, false, nil
	}
	home, err := b.home(wanted.Provider)
	if err != nil {
		return nil, false, err
	}
	b.mutex.Lock()
	defer b.mutex.Unlock()
	files, err := known.files(ctx, home, wanted)
	if err != nil || len(files) == 0 {
		return nil, false, err
	}
	open := b.open(wanted.Provider+" "+wanted.Conversation, files)
	for _, file := range files {
		if err := open.goOn(ctx, file, func(line []byte) (request, bool) { return known.read(line, wanted) }); err != nil {
			return nil, false, err
		}
	}
	return open.spans(wanted.Since), true, nil
}

func (b *Book) open(name string, files []string) *page {
	now := time.Now()
	for other, page := range b.pages {
		if now.Sub(page.asked) > remembered {
			delete(b.pages, other)
		}
	}
	open := b.pages[name]
	if open == nil || slices.ContainsFunc(files, open.isRewritten) {
		open = &page{through: map[string]int64{}, requests: map[string]request{}}
		b.pages[name] = open
	}
	open.asked = now
	return open
}

func (p *page) isRewritten(file string) bool {
	told, err := os.Stat(file)
	return err == nil && told.Size() < p.through[file]
}

func (p *page) goOn(ctx context.Context, path string, read func(line []byte) (request, bool)) error {
	file, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	if _, err := file.Seek(p.through[path], io.SeekStart); err != nil {
		return err
	}
	lines := bufio.NewReaderSize(file, readAtOnce)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		line, err := lines.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read a conversation: %w", err)
		}
		p.through[path] += int64(len(line))
		if made, isRequest := read(line); isRequest && !made.at.IsZero() {
			p.requests[made.id] = made
		}
	}
}

func (p *page) spans(since *time.Time) []nodelink.AgentTokensInSpan {
	sums := map[time.Time]nodelink.AgentTokens{}
	for _, made := range p.requests {
		if since == nil || !made.at.Before(*since) {
			at := made.at.UTC().Truncate(nodelink.TokenSpan)
			sums[at] = sums[at].Plus(made.used)
		}
	}
	spans := make([]nodelink.AgentTokensInSpan, 0, len(sums))
	for at, used := range sums {
		spans = append(spans, nodelink.AgentTokensInSpan{At: at, AgentTokens: used})
	}
	slices.SortFunc(spans, func(one, other nodelink.AgentTokensInSpan) int { return one.At.Compare(other.At) })
	return spans
}
