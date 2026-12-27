package update

import (
	"bufio"
	"context"
	"io"
	"sync/atomic"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Apprentice struct {
	*standing
	output io.Writer
	look   time.Duration
	proven chan struct{}
	passed atomic.Bool
}

func NewApprentice(output io.Writer, pace Pace) *Apprentice {
	return &Apprentice{
		standing: newStanding(nodelink.UpdateRunning, ""),
		output:   output,
		look:     pace.Look,
		proven:   make(chan struct{}),
	}
}

func (a *Apprentice) Linked(nodelink.HubRelease) { a.tell(wordLinked) }
func (a *Apprentice) Unlinked()                  { a.tell(wordUnlinked) }
func (a *Apprentice) Told(nodelink.HubRelease)   {}

func (a *Apprentice) tell(word string) {
	_, _ = io.WriteString(a.output, word+"\n")
}

func (a *Apprentice) Listen(input io.Reader) {
	lines := bufio.NewScanner(input)
	for lines.Scan() {
		if lines.Text() == wordLeave && a.passed.CompareAndSwap(false, true) {
			close(a.proven)
		}
	}
}

func (a *Apprentice) Care(ctx context.Context, computer Computer) (leaves bool) {
	select {
	case <-ctx.Done():
		return false
	case <-a.proven:
	}
	a.say(nodelink.UpdateNone, "")
	for computer.Rest() != "" {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(a.look):
		}
	}
	return true
}
