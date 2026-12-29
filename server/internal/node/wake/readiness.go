package wake

import (
	"context"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const readInterval = 15 * time.Minute

func (e *Executor) reportReadiness(ctx context.Context, hub node.Caller) error {
	looking, cancel := context.WithTimeout(ctx, lookTimeout)
	defer cancel()
	found, err := e.look(looking)
	if err != nil {
		return err
	}
	calling, cancelCall := context.WithTimeout(ctx, callTimeout)
	defer cancelCall()
	return hub.Call(calling, nodelink.MethodWakeReadiness, e.readiness(looking, found.usable()), nil)
}

func (e *Executor) readiness(ctx context.Context, cards []card) nodelink.WakeReadiness {
	cable, wired := checkCable(e.system, cards)
	return nodelink.WakeReadiness{
		Checks:           append([]nodelink.WakeCheck{cable}, e.read(ctx, wired)...),
		CannotWakeOthers: e.isRefused.Load(),
	}
}

func checkCable(system string, cards []card) (nodelink.WakeCheck, *card) {
	if best := bestCard(cards, nodelink.MediumWired); best != nil {
		return nodelink.WakeCheck{Name: nodelink.WakeCheckCable, State: nodelink.WakeCheckOK, Card: best.name}, best
	}
	if best := bestCard(cards, nodelink.MediumWireless); best != nil {
		found := nodelink.WakeCheck{Name: nodelink.WakeCheckCable, State: nodelink.WakeCheckMissing, Card: best.name}
		if system == "darwin" {
			found.State = nodelink.WakeCheckLimited
		}
		return found, nil
	}
	return nodelink.WakeCheck{Name: nodelink.WakeCheckCable, State: nodelink.WakeCheckUnknown}, nil
}

func bestCard(cards []card, medium nodelink.CardMedium) *card {
	hasRouter := func(found card) bool { return found.medium == medium && len(found.networks[0].router) > 0 }
	index := slices.IndexFunc(cards, hasRouter)
	if index < 0 {
		index = slices.IndexFunc(cards, func(found card) bool { return found.medium == medium })
	}
	if index < 0 {
		return nil
	}
	return &cards[index]
}

func stateOf(isRight bool) nodelink.WakeCheckState {
	if isRight {
		return nodelink.WakeCheckOK
	}
	return nodelink.WakeCheckMissing
}
