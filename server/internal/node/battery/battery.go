package battery

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	pollInterval   = 30 * time.Second
	reportInterval = 5 * time.Minute
	readTimeout    = 5 * time.Second
	callTimeout    = 10 * time.Second
)

var errNoBattery = errors.New("this computer has no battery")

type reading struct {
	Level    int
	Charging bool
}

type Executor struct {
	read   func(ctx context.Context) (reading, error)
	logger *slog.Logger
}

func New(_ config.Node, logger *slog.Logger) *Executor {
	return &Executor{read: readBattery, logger: logger}
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityBattery
}

func (e *Executor) Available(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	_, err := e.read(ctx)
	return err
}

func (e *Executor) Handlers(node.Caller) map[string]nodelink.Handler {
	return nil
}

func (e *Executor) Run(ctx context.Context, hub node.Caller) error {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	reports := reporter{executor: e, hub: hub}
	for {
		reports.poll(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

type reporter struct {
	executor   *Executor
	hub        node.Caller
	reported   reading
	reportedAt time.Time
	problem    string
}

func (r *reporter) poll(ctx context.Context) {
	err := r.report(ctx)
	if ctx.Err() != nil {
		return
	}
	problem := ""
	if err != nil {
		problem = err.Error()
	}
	if err != nil && problem != r.problem {
		r.executor.logger.Warn("report the battery", "error", err)
	}
	r.problem = problem
}

func (r *reporter) report(ctx context.Context) error {
	reading, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	current, err := r.executor.read(reading)
	if err != nil {
		return err
	}
	now := time.Now()
	if current == r.reported && now.Sub(r.reportedAt) <= reportInterval-pollInterval {
		return nil
	}
	calling, cancelCall := context.WithTimeout(ctx, callTimeout)
	defer cancelCall()
	report := nodelink.BatteryReport{Level: current.Level, Charging: current.Charging, MeasuredAt: now.UTC()}
	err = r.hub.Call(calling, nodelink.MethodBatteryReport, report, nil)
	if err != nil && !nodelink.HasCode(err, nodelink.CodeForbidden) {
		return err
	}
	r.reported = current
	r.reportedAt = now
	return nil
}
