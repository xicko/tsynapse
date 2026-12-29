package wake

import (
	"context"
	"errors"
	"syscall"
	"time"

	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/node"
)

const (
	macSystem  = "darwin"
	macRefusal = "macOS does not let tsyn use the local network. Allow tsyn under System Settings > Privacy & Security > Local Network"

	untilAllowed = time.Minute
)

func isRefusedByMac(system string, err error) bool {
	return system == macSystem && errors.Is(err, syscall.EHOSTUNREACH)
}

func (e *Executor) tryLocalNetwork(ctx context.Context) {
	found, err := e.look(ctx)
	if err != nil {
		return
	}
	var failures []error
	isOpen := false
	for _, target := range found.outlets() {
		if err := e.sendInto(ctx, target, found.toItself()); err != nil {
			failures = append(failures, err)
			continue
		}
		isOpen = true
	}
	failed := errors.Join(failures...)
	isRefused := !isOpen && isRefusedByMac(e.system, failed)
	if failed != nil && !isOpen && !e.isRefused.Load() {
		e.logger.Warn("prepare to wake other computers", "error", e.explain(failed))
	}
	if isOpen || isRefused {
		e.isRefused.Store(isRefused)
	}
}

func (s survey) toItself() [][]byte {
	for _, own := range s.usable() {
		if packet, err := magicPacket(own.address.String()); err == nil {
			return [][]byte{packet}
		}
	}
	return nil
}

func (e *Executor) followLocalNetwork(ctx context.Context, hub node.Caller) {
	told := e.isRefused.Load()
	for {
		pause := readInterval
		if e.isRefused.Load() {
			pause = untilAllowed
		}
		if !tstime.Sleep(ctx, pause) {
			return
		}
		if e.isRefused.Load() {
			e.tryLocalNetwork(ctx)
		}
		if current := e.isRefused.Load(); current != told && e.reportReadiness(ctx, hub) == nil {
			told = current
		}
	}
}

func (e *Executor) noteSending(sent bool, failed error) {
	switch {
	case sent:
		e.isRefused.Store(false)
	case isRefusedByMac(e.system, failed):
		e.isRefused.Store(true)
	}
}
