package processes

import (
	"context"
	"os"
	"time"
)

const forcePatience = 5 * time.Second

func EndWithChildren(ctx context.Context, leader int, patience time.Duration) {
	ctx, cancel := context.WithTimeout(ctx, patience+forcePatience)
	defer cancel()
	found, err := listRunning()
	if err != nil {
		return
	}
	family := familyIn(found, map[int]running{leader: found[leader]})
	stop(ctx, family, false)
	waitFor(ctx, family, patience)
	for ctx.Err() == nil {
		found, err := listRunning()
		if err != nil {
			return
		}
		if family = familyIn(found, family); len(family) == 0 {
			return
		}
		stop(ctx, family, true)
		waitFor(ctx, family, endLook)
	}
}

func familyIn(found, known map[int]running) map[int]running {
	family := map[int]running{}
	for id, process := range known {
		if now, isRunning := found[id]; isRunning && now.started == process.started {
			family[id] = now
		}
	}
	for grown := true; grown; {
		grown = false
		for id, process := range found {
			parent, isChild := family[process.parent]
			if _, isKnown := family[id]; isKnown || !isChild || process.started < parent.started || id == os.Getpid() {
				continue
			}
			family[id] = process
			grown = true
		}
	}
	return family
}
