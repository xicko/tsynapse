package livetext

import (
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

type Board struct {
	mutex   sync.Mutex
	version int64
	blocks  []*block
	ended   []Ending
	readers map[*Reader]struct{}
}

type block struct {
	id       string
	kind     string
	tool     string
	at       int64
	text     []byte
	endedAt  int64
	sequence int64
}

func NewBoard() *Board {
	return &Board{readers: map[*Reader]struct{}{}}
}

func (b *block) end() int64 {
	return b.at + int64(len(b.text))
}

func (b *block) isOpen() bool {
	return b.endedAt == 0
}

func (b *block) shown() Block {
	return Block{ID: b.id, Kind: b.kind, Tool: b.tool, At: b.at, Text: string(b.text)}
}

func (b *block) append(text string) {
	limit := allowances[b.kind].bytes
	b.text = append(b.text, text...)
	if len(b.text) <= limit+limit/4 {
		return
	}
	cut := len(b.text) - limit
	for cut < len(b.text) && !utf8.RuneStart(b.text[cut]) {
		cut++
	}
	b.at += int64(cut)
	b.text = slices.Clone(b.text[cut:])
}

func (b *Board) Open(frame Frame) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.open(frame)
}

func (b *Board) open(frame Frame) {
	if !frame.isValid() || b.find(frame.ID) != nil {
		return
	}
	b.makeRoom(frame.Kind)
	b.prune()
	added := &block{id: frame.ID, kind: frame.Kind, tool: frame.Tool, at: frame.At}
	added.append(strings.ToValidUTF8(frame.Text, "\uFFFD"))
	b.blocks = append(b.blocks, added)
	b.changed()
}

func (b *Board) makeRoom(kind string) {
	open := 0
	for _, known := range b.blocks {
		if known.kind == kind && known.isOpen() {
			open++
		}
	}
	for _, known := range b.blocks {
		if open < allowances[kind].open {
			return
		}
		if known.kind == kind && known.isOpen() {
			b.finish(known, 0)
			open--
		}
	}
}

func (b *Board) Append(id, text string) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	known := b.find(id)
	if known == nil || !known.isOpen() || text == "" {
		return
	}
	known.append(strings.ToValidUTF8(text, "\uFFFD"))
	b.changed()
}

func (b *Board) End(id string, sequence int64) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	if known := b.find(id); known != nil && known.isOpen() {
		b.finish(known, sequence)
		b.prune()
	}
}

func (b *Board) finish(known *block, sequence int64) {
	b.changed()
	known.endedAt, known.sequence = b.version, sequence
	b.ended = append(b.ended, Ending{ID: known.id, Sequence: sequence})
	b.ended = b.ended[max(0, len(b.ended)-recentEnds):]
}

func (b *Board) Clear() {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	for _, known := range b.blocks {
		if known.isOpen() {
			b.finish(known, 0)
		}
	}
	b.prune()
}

func (b *Board) OpenBlocks() []string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	var open []string
	for _, known := range b.blocks {
		if known.isOpen() {
			open = append(open, known.id)
		}
	}
	return open
}

func (b *Board) Merge(blocks []Block) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	for _, told := range blocks {
		known := b.find(told.ID)
		if known == nil {
			b.open(told.opening())
			continue
		}
		if !known.isOpen() {
			continue
		}
		b.catchUp(known, told)
	}
}

func (b *Board) catchUp(known *block, told Block) {
	missing := known.end() - told.At
	switch {
	case missing >= 0 && missing <= int64(len(told.Text)):
		known.append(told.Text[missing:])
	default:
		known.at, known.text = told.At, nil
		known.append(told.Text)
	}
	b.changed()
}

func (b *Board) find(id string) *block {
	for _, known := range b.blocks {
		if known.id == id {
			return known
		}
	}
	return nil
}

func (b *Board) changed() {
	b.version++
	for reader := range b.readers {
		reader.tell()
	}
}

func (b *Board) prune() {
	passed := b.version
	for reader := range b.readers {
		passed = min(passed, reader.seen)
	}
	lingering := 0
	for _, known := range b.blocks {
		if !known.isOpen() {
			lingering++
		}
	}
	b.blocks = slices.DeleteFunc(b.blocks, func(known *block) bool {
		if known.isOpen() || (known.endedAt > passed && lingering <= recentEnds/2) {
			return false
		}
		lingering--
		return true
	})
}
