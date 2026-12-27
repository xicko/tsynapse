package conversations

import (
	"context"
	"errors"
	"io"
	"math"
	"slices"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	firstLook   = 1 << 20
	widerLook   = 4
	longestSaid = 32 << 10
)

var errNoConversation = nodelink.Errorf(nodelink.CodeNotFound, "this conversation is not on this computer any more")

func (l *Library) Read(ctx context.Context, wanted nodelink.AgentConversationWanted) (nodelink.AgentConversationPart, error) {
	files, err := l.files()
	place := slices.IndexFunc(files, func(file kept) bool {
		return file.id == wanted.Conversation && (wanted.Provider == "" || wanted.Provider == file.provider)
	})
	if place < 0 {
		return nodelink.AgentConversationPart{}, errors.Join(errNoConversation, err)
	}
	file := files[place]
	known, err := factsOf(ctx, file)
	if err != nil {
		return nodelink.AgentConversationPart{}, err
	}
	if known.isHelper || known.folder == "" || !l.isForAgents(known.folder) {
		return nodelink.AgentConversationPart{}, errNoConversation
	}
	part := nodelink.AgentConversationPart{AgentKeptConversation: known.describe(file)}
	limit := max(1, min(wanted.Limit, nodelink.MostReadMessages))
	if wanted.From != nil {
		part.Said, part.Before, part.From, err = after(ctx, file, *wanted.From, limit)
	} else {
		part.Said, part.Before, part.From, err = before(ctx, file, wanted.Before, limit)
	}
	return part, err
}

func after(ctx context.Context, file kept, from int64, limit int) (said []nodelink.AgentSaid, earlier, later *int64, err error) {
	from = max(0, min(from, file.size))
	said = []nodelink.AgentSaid{}
	err = eachSaid(ctx, file, from, math.MaxInt64, func(one nodelink.AgentSaid) bool {
		if len(said) == limit {
			later = &one.Position
			return false
		}
		said = append(said, one)
		return true
	})
	if from > 0 {
		earlier = &from
	}
	return said, earlier, later, err
}

func before(ctx context.Context, file kept, end int64, limit int) (said []nodelink.AgentSaid, earlier, later *int64, err error) {
	if end > 0 && end < file.size {
		later = &end
	} else {
		end = file.size
	}
	for look := int64(firstLook); ; look *= widerLook {
		start := max(0, end-look)
		said = []nodelink.AgentSaid{}
		err := eachSaid(ctx, file, start, end, func(one nodelink.AgentSaid) bool {
			if len(said) > limit {
				said = said[1:]
			}
			said = append(said, one)
			return true
		})
		if err != nil {
			return nil, nil, nil, err
		}
		if len(said) > limit {
			said = said[1:]
			return said, &said[0].Position, later, nil
		}
		if start == 0 {
			return said, nil, later, nil
		}
	}
}

func eachSaid(ctx context.Context, file kept, start, end int64, take func(one nodelink.AgentSaid) bool) error {
	form := formats[file.provider]
	source, err := open(file, max(0, start-1))
	if err != nil {
		return err
	}
	defer func() { _ = source.Close() }()
	kept := newLines(source, max(0, start-1), form.skips)
	if start > 0 {
		if err := kept.toNextLine(); err != nil {
			return ignoringEnd(err)
		}
	}
	steps := int64(0)
	return kept.each(ctx, func(at int64, line []byte) bool {
		if at >= end {
			return false
		}
		read := form.read(line)
		if read.kind == "" {
			steps += read.steps
			return true
		}
		text := shorten.Bytes(read.text, longestSaid)
		goesOn := take(nodelink.AgentSaid{Position: at, Kind: read.kind, Text: text, At: read.at.UTC(), Steps: steps, Cut: len(text) < len(read.text)})
		steps = read.steps
		return goesOn
	})
}

func ignoringEnd(err error) error {
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}
