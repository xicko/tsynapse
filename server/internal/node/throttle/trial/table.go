package trial

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const legend = `limit      what agents may take of the whole computer
reached    what this load took of it, with everything it started
computer   what everything on this computer took
late       how late a small task beside the load was, in 99 of 100 cases

`

func (t *trial) print(text string, values ...any) {
	_, _ = fmt.Fprintf(t.plan.Output, text, values...)
}

func (t *trial) printHead(ctx context.Context) {
	way := "exactly, by the system"
	if t.throttle.IsApproximate(ctx) {
		way = "approximately, in short turns"
	}
	t.print("%d processors, limited %s\n\n%s", processes.Processors(), way, legend)
	heads := []string{"limit", "reached"}
	if len(t.parts) > 1 {
		for _, one := range t.parts {
			heads = append(heads, one.name)
		}
	}
	for _, head := range append(heads, "computer", "late", "processes") {
		t.print("%10s", head)
	}
	t.print("\n")
}

func (t *trial) printRow(percent int, reading processes.Reading) {
	reached, count, parts := 0.0, 0, strings.Builder{}
	for _, one := range t.parts {
		share := reading.Shares[one.name]
		reached += share.Processor
		count += share.Processes
		if len(t.parts) > 1 {
			fmt.Fprintf(&parts, "%9.1f%%", share.Processor)
		}
	}
	t.taken += reached * reading.Over.Seconds()
	t.over += reading.Over
	late := t.late.take().Round(100 * time.Microsecond)
	t.print("%9d%%%9.1f%%%s%9.1f%%%10s%10d\n", percent, reached, parts.String(), reading.Busy, late, count)
}

func (t *trial) printAverage() {
	if t.over > 0 {
		t.print("\n%.1f%% on average over %s\n", t.taken/t.over.Seconds(), t.over.Round(time.Second))
	}
}
