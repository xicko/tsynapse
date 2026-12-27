package conversations

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"runtime"
	"slices"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	findPatience = 9 * time.Second
	mostReaders  = 4
)

type findings struct {
	mutex sync.Mutex
	nodelink.AgentFoundConversations
}

func (l *Library) Find(ctx context.Context, asked nodelink.AgentConversationSearch) (nodelink.AgentFoundConversations, error) {
	wanted, err := wordsOf(asked.Query)
	if err != nil {
		return nodelink.AgentFoundConversations{}, err
	}
	files, err := l.files()
	found := findings{AgentFoundConversations: nodelink.AgentFoundConversations{Conversations: []nodelink.AgentFoundConversation{}, Complete: err == nil}}
	except := map[string]bool{}
	for _, id := range asked.Except {
		except[id] = true
	}
	reading, cancel := context.WithTimeout(ctx, findPatience)
	defer cancel()
	var readers errgroup.Group
	next := make(chan kept)
	for range max(1, min(mostReaders, runtime.NumCPU()/2)) {
		readers.Go(func() error {
			sought := wanted
			for file := range next {
				l.look(reading, file, &sought, &found)
			}
			return nil
		})
	}
	for _, file := range files {
		if except[file.id] {
			continue
		}
		if reading.Err() != nil || found.isFull() {
			found.cut()
			break
		}
		next <- file
	}
	close(next)
	_ = readers.Wait()
	if ctx.Err() != nil {
		return nodelink.AgentFoundConversations{}, ctx.Err()
	}
	slices.SortFunc(found.Conversations, func(one, other nodelink.AgentFoundConversation) int { return other.ChangedAt.Compare(one.ChangedAt) })
	if len(found.Conversations) > nodelink.MostFoundConversations {
		found.Conversations, found.Complete = found.Conversations[:nodelink.MostFoundConversations], false
	}
	return found.AgentFoundConversations, nil
}

func (l *Library) look(ctx context.Context, file kept, wanted *words, found *findings) {
	source, err := open(file, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err != nil {
		found.cut()
		return
	}
	defer func() { _ = source.Close() }()
	form, known, isElsewhere := formats[file.provider], facts{}, false
	kept, candidates := newLines(source, 0, form.skips), []int64{}
	err = kept.each(ctx, func(at int64, line []byte) bool {
		if wanted.mayBeIn(line) {
			candidates = append(candidates, at)
		}
		if !known.areKnown() || form.names(line) {
			known.learn(form.read(line))
			isElsewhere = known.folder != "" && !l.isForAgents(known.folder)
		}
		return !known.isHelper && !isElsewhere
	})
	switch {
	case err != nil:
		found.cut()
		return
	case known.isHelper || known.folder == "":
		return
	case isElsewhere:
		found.leaveOut()
		return
	case known.prompt == "":
		return
	}
	one := nodelink.AgentFoundConversation{AgentKeptConversation: known.describe(file)}
	if !wanted.areIn(one.Title + "\n" + one.Directory) {
		one.Hit, err = lastHit(ctx, kept, source, form, wanted, candidates)
		if err != nil {
			found.cut()
		}
		if one.Hit == nil {
			return
		}
	}
	found.add(one)
}

func lastHit(ctx context.Context, kept *lines, source io.ReadSeeker, form format, wanted *words, candidates []int64) (*nodelink.AgentSaid, error) {
	for _, at := range slices.Backward(candidates) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := kept.moveTo(source, at); err != nil {
			return nil, err
		}
		_, line, err := kept.next()
		if err != nil {
			return nil, err
		}
		if read := form.read(line); read.kind != "" && wanted.areIn(read.text) {
			return &nodelink.AgentSaid{Position: at, Kind: read.kind, Text: wanted.partAround(read.text), At: read.at.UTC()}, nil
		}
	}
	return nil, nil
}

func (f *findings) add(one nodelink.AgentFoundConversation) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.Conversations = append(f.Conversations, one)
}

func (f *findings) leaveOut() {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.Elsewhere++
}

func (f *findings) cut() {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.Complete = false
}

func (f *findings) isFull() bool {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return len(f.Conversations) > nodelink.MostFoundConversations
}
