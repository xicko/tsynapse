package install

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/bell"
	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/node/seat"
	"github.com/xicko/tsynapse/server/internal/node/terminal"
)

const (
	busyWait = "wait"
	busyEnd  = "end"
	busyStop = "stop"

	tooOldToSay = "whatever it does. It is older than this version and cannot say what that is"
)

var (
	ErrAtWork = errors.New("nothing was changed")

	errWhenBusy   = errors.New("--when-busy is wait, end or stop")
	errNobodyHere = fmt.Errorf("%w, because nobody can be asked here. Add --when-busy wait to install when all of it is done, or --when-busy end to end it now", ErrAtWork)
	errOnlyEnd    = fmt.Errorf("%w, because nobody can be asked here and this node cannot say when it is done. Add --when-busy end to end it now", ErrAtWork)
	errCannotWait = fmt.Errorf("%w, because this node cannot say when it is done. Add --when-busy end to end it now", ErrAtWork)
)

type visitor struct {
	bell   *bell.Bell
	by     node.Asker
	how    string
	asks   func(ctx context.Context, mayWait bool) (string, error)
	say    reporter
	pause  time.Duration
	brief  time.Duration
	isTold bool
}

func checkWhenBusy(how string) error {
	if slices.Contains([]string{"", busyWait, busyEnd, busyStop}, how) {
		return nil
	}
	return errWhenBusy
}

func stayAsleep() {}

func (c Computer) untilTheNodeRests(ctx context.Context, how string, output io.Writer) (wake func(), err error) {
	v := &visitor{
		by:  node.Asker{Agent: processes.OwnMark(), InTerminal: terminal.EndsWithNode()},
		how: how, say: reporterTo(output), pause: c.pause, brief: 5 * c.pause,
		asks: func(ctx context.Context, mayWait bool) (string, error) { return c.ask(ctx, output, mayWait) },
	}
	var work []node.Work
	if v.bell, err = bell.Find(c.folder()); err == nil {
		work, err = v.bell.Work(ctx, v.by)
	}
	switch {
	case err == nil:
	case !errors.Is(err, bell.ErrNobody):
		return nil, err
	case seat.IsTaken(c.folder()):
		return stayAsleep, v.choose(ctx, []node.Work{{What: tooOldToSay}}, false)
	default:
		return stayAsleep, nil
	}
	for _, own := range work {
		if own.Own {
			v.say("%s ends with the node, too", own.What)
		}
	}
	return v.wait(ctx)
}

func (v *visitor) wait(ctx context.Context) (wake func(), err error) {
	started, waitsFor := time.Now(), ""
	for {
		work, wake, err := v.bell.Rest(ctx, v.by)
		switch {
		case ctx.Err() != nil:
			return nil, fmt.Errorf("%w: %w", ErrAtWork, ctx.Err())
		case errors.Is(err, bell.ErrNobody):
			return stayAsleep, nil
		case err != nil:
			return nil, err
		case len(work) == 0:
			return wake, nil
		}
		work = slices.DeleteFunc(work, func(one node.Work) bool { return one.Own || one.Brief })
		if len(work) > 0 {
			started = time.Now()
		} else if clock.AwakeSince(started) >= v.brief {
			return stayAsleep, nil
		}
		if len(work) > 0 && !v.isTold {
			if err := v.choose(ctx, work, true); err != nil || v.how == busyEnd {
				return stayAsleep, err
			}
			v.say("waiting. Ctrl+C stops here, and nothing is changed")
			waitsFor = inOneLine(work)
		}
		if names := inOneLine(work); names != "" && names != waitsFor {
			v.say("still waiting for %s", names)
			waitsFor = names
		}
		select {
		case <-ctx.Done():
		case <-time.After(v.pause):
		}
	}
}

func (v *visitor) choose(ctx context.Context, work []node.Work, mayWait bool) (err error) {
	v.isTold = true
	v.say("the installation starts the node of this computer again. This ends:")
	for _, one := range work {
		v.say("  - %s", one.What)
	}
	if v.how == "" {
		if v.how, err = v.asks(ctx, mayWait); err != nil {
			return err
		}
	}
	switch {
	case v.how == busyStop:
		return ErrAtWork
	case v.how == busyWait && !mayWait:
		return errCannotWait
	default:
		return nil
	}
}

func inOneLine(work []node.Work) string {
	names := make([]string, 0, len(work))
	for _, one := range work {
		names = append(names, one.What)
	}
	return strings.Join(names, ", ")
}
