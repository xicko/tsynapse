package comeback

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/coreos/go-systemd/v22/dbus"

	"github.com/xicko/tsynapse/server/internal/node/systemd"
)

const (
	serviceEnding = ".service"
	ownService    = "tsynapse-node.service"
	runningState  = "running"
	onDemand      = "dbus"
)

var (
	alwaysWanted  = []string{"enabled", "enabled-runtime", "generated"}
	startedByHand = []string{"disabled", "linked", "linked-runtime"}
)

type services struct {
	counts map[string]bool
}

func (s *services) list(ctx context.Context) ([]Thing, error) {
	var found []Thing
	ask := func(ofSystem bool) systemd.Work {
		return func(ctx context.Context, conn *dbus.Conn) error {
			listed, err := s.running(ctx, conn, ofSystem)
			found = append(found, listed...)
			return err
		}
	}
	if err := systemd.OfSystem(ctx, ask(true)); err != nil {
		return nil, err
	}
	if err := systemd.OfUser(ctx, ask(false)); err != nil {
		return nil, err
	}
	return found, nil
}

func (s *services) running(ctx context.Context, conn *dbus.Conn, ofSystem bool) ([]Thing, error) {
	units, err := conn.ListUnitsByPatternsContext(ctx, []string{runningState}, []string{"*" + serviceEnding})
	if err != nil {
		return nil, fmt.Errorf("list the services: %w", err)
	}
	var found []Thing
	for _, unit := range units {
		one := Thing{Kind: Service, Name: strings.TrimSuffix(unit.Name, serviceEnding), OfSystem: ofSystem}
		counts, isKnown := s.counts[one.ID()]
		if !isKnown {
			if counts, err = comesBack(ctx, conn, unit.Name); err != nil {
				return nil, err
			}
			s.counts[one.ID()] = counts
		}
		if counts {
			found = append(found, one)
		}
	}
	return found, nil
}

func comesBack(ctx context.Context, conn *dbus.Conn, unit string) (bool, error) {
	about, err := conn.GetUnitPropertiesContext(ctx, unit)
	kind, kindErr := conn.GetServicePropertyContext(ctx, unit, "Type")
	if err := errors.Join(err, kindErr); err != nil {
		return false, fmt.Errorf("read about a service: %w", err)
	}
	state, _ := about["UnitFileState"].(string)
	triggers, _ := about["TriggeredBy"].([]string)
	started, _ := kind.Value.Value().(string)
	return matters(unit, state, started, triggers), nil
}

func matters(unit, state, kind string, triggers []string) bool {
	if unit == ownService || kind == onDemand {
		return false
	}
	return slices.Contains(alwaysWanted, state) || (slices.Contains(startedByHand, state) && len(triggers) == 0)
}
