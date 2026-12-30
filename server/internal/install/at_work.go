package install

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"time"

	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/bell"
	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/node/seat"
	"github.com/xicko/tsynapse/server/internal/node/terminal"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	busyWait = "wait"
	busyEnd  = "end"
	busyStop = "stop"

	tooOldToSay = "whatever it does. It is older than this version and cannot say what that is"
	noAnswer    = "whatever it does. It does not answer right now"
)

var (
	ErrAtWork = errors.New("nothing was changed")

	errWhenBusy   = errors.New("--when-busy is wait, end or stop")
	errEndOrStop  = errors.New("--when-busy is end or stop")
	errNobodyHere = fmt.Errorf("%w, because nobody can be asked here. Add --when-busy wait to install when all of it is done, or --when-busy end to end it now", ErrAtWork)
	errOnlyEnd    = fmt.Errorf("%w, because nobody can be asked here and this node cannot say when it is done. Add --when-busy end to end it now", ErrAtWork)
	errNobodyEnds = fmt.Errorf("%w, because nobody can be asked here. Add --when-busy end to end it and remove the node", ErrAtWork)
	errCannotWait = fmt.Errorf("%w, because this node cannot say when it is done. Add --when-busy end to end it now", ErrAtWork)
)

type visitor struct {
	folder string
	bell   *bell.Bell
	by     node.Asker
	how    string
	ends   wording.Text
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
		folder: c.folder(), by: whoAsks(), how: how, say: c.reporterTo(output), pause: c.pause, brief: 5 * c.pause,
		ends: wording.Say("the installation starts the node of this computer again. This ends:"),
		asks: func(ctx context.Context, mayWait bool) (string, error) {
			return c.ask(ctx, output, mayWait, nobodyHere(mayWait))
		},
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
	v.nameOwn(work)
	return v.wait(ctx)
}

func (c Computer) mayEndWork(ctx context.Context, how string, output io.Writer, countKept func() (int, error)) error {
	v := &visitor{
		by: whoAsks(), how: how, say: c.reporterTo(output), ends: wording.Say("removing the node ends:"),
		asks: func(ctx context.Context, _ bool) (string, error) {
			return c.ask(ctx, output, false, errNobodyEnds)
		},
	}
	work, workErr := c.workOfService(ctx, v.by)
	kept, keptErr := countKept()
	if err := errors.Join(workErr, keptErr); err != nil {
		if how != busyEnd {
			return fmt.Errorf("%w, because it is not known what would end. Add --when-busy end to remove the node anyway: %w", ErrAtWork, err)
		}
		v.say(wording.Say("it is not known what else ends: %v", err))
	}
	switch kept {
	case 0:
	case 1:
		work = append(work, node.Work{What: "a terminal in tmux"})
	default:
		work = append(work, node.Work{What: fmt.Sprintf("%d terminals in tmux", kept)})
	}
	v.nameOwn(work)
	work = slices.DeleteFunc(work, func(one node.Work) bool { return one.Own || one.Brief })
	if len(work) == 0 {
		return nil
	}
	return v.choose(ctx, work, false)
}

func (c Computer) workOfService(ctx context.Context, by node.Asker) ([]node.Work, error) {
	_, err := os.Lstat(c.program())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("look for the installed node: %w", err)
	}
	hung, err := bell.Find(c.folder())
	if err == nil {
		var work []node.Work
		if work, err = hung.Work(ctx, by); err == nil {
			return work, nil
		}
	}
	if !errors.Is(err, bell.ErrNobody) {
		return nil, err
	}
	if seat.IsTaken(c.folder()) {
		return []node.Work{{What: tooOldToSay}}, nil
	}
	return nil, nil
}

func whoAsks() node.Asker {
	return node.Asker{Agent: processes.OwnMark(), InTerminal: terminal.EndsWithNode()}
}

func (v *visitor) nameOwn(work []node.Work) {
	for _, own := range work {
		if own.Own {
			v.say(wording.Say("%s ends with the node, too", wording.Known(own.What)))
		}
	}
}

func (v *visitor) wait(ctx context.Context) (wake func(), err error) {
	started, waitsFor := time.Now(), wording.Text{}
	for {
		work, wake, err := v.bell.Rest(ctx, v.by)
		switch {
		case ctx.Err() != nil:
			return nil, fmt.Errorf("%w: %w", ErrAtWork, ctx.Err())
		case errors.Is(err, bell.ErrNobody) && !seat.IsTaken(v.folder):
			return stayAsleep, nil
		case errors.Is(err, bell.ErrNobody):
			work = v.findAgain()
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
			v.say(wording.Say("waiting. Ctrl+C stops here, and nothing is changed"))
			waitsFor = inOneLine(work)
		}
		if names := inOneLine(work); !names.IsEmpty() && names != waitsFor {
			v.say(wording.Say("still waiting for %s", names))
			waitsFor = names
		}
		tstime.Sleep(ctx, v.pause)
	}
}

func (v *visitor) findAgain() []node.Work {
	if found, err := bell.Find(v.folder); err == nil {
		v.bell = found
	}
	return []node.Work{{What: noAnswer}}
}

func (v *visitor) choose(ctx context.Context, work []node.Work, mayWait bool) (err error) {
	v.isTold = true
	v.say(v.ends)
	for _, one := range work {
		v.say(inside(wording.Known(one.What)))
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

func inOneLine(work []node.Work) wording.Text {
	names := make([]wording.Text, 0, len(work))
	for _, one := range work {
		names = append(names, wording.Known(one.What))
	}
	return wording.Join(names, ", ")
}
