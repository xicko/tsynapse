package terminal

import (
	"bytes"
	"context"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	longestCutLine = 4 << 10
	betweenParts   = time.Second
)

type lastOutput struct {
	mutex sync.Mutex
	kept  []byte
	total int64
}

func (o *lastOutput) Write(data []byte) (int, error) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.total += int64(len(data))
	o.kept = append(o.kept, data[max(0, len(data)-nodelink.CommandOutputEnd):]...)
	if len(o.kept) > 2*nodelink.CommandOutputEnd {
		o.kept = append(o.kept[:0], o.kept[len(o.kept)-nodelink.CommandOutputEnd:]...)
	}
	return len(data), nil
}

func (o *lastOutput) text() (text string, leftOut int64) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	end := o.kept[max(0, len(o.kept)-nodelink.CommandOutputEnd):]
	if int64(len(end)) < o.total {
		if line := bytes.IndexByte(end[:min(len(end), longestCutLine)], '\n'); line >= 0 {
			end = end[line+1:]
		}
	}
	return strings.ToValidUTF8(string(end), string(utf8.RuneError)), o.total - int64(len(end))
}

func (o *lastOutput) after(sent int64) (part nodelink.TerminalPart, reached int64) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	fresh := o.kept[max(0, int64(len(o.kept))-(o.total-sent)):]
	fresh = fresh[max(0, len(fresh)-nodelink.CommandOutputEnd):]
	fresh = fresh[:len(fresh)-halfLetter(fresh)]
	reached = o.total - int64(halfLetter(o.kept))
	part.Text = strings.ToValidUTF8(string(fresh), string(utf8.RuneError))
	part.LeftOut = reached - sent - int64(len(fresh))
	return part, reached
}

func halfLetter(text []byte) int {
	for size := 1; size < utf8.UTFMax && size <= len(text); size++ {
		if start := text[len(text)-size]; utf8.RuneStart(start) {
			if utf8.FullRune(text[len(text)-size:]) {
				return 0
			}
			return size
		}
	}
	return 0
}

func (o *lastOutput) follow(ctx context.Context, stream *nodelink.Stream) (stop func()) {
	ctx, cancel := context.WithCancel(ctx)
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		ticker := time.NewTicker(betweenParts)
		defer ticker.Stop()
		var sent int64
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			part, reached := o.after(sent)
			if reached == sent {
				continue
			}
			if stream.Send(ctx, part) != nil {
				return
			}
			sent = reached
		}
	}()
	return func() {
		cancel()
		<-finished
	}
}
