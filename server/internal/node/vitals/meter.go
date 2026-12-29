package vitals

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/sensors"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/graphics"
	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Meter struct {
	computer func(ctx context.Context) (processes.Computer, error)
	uptime   func(ctx context.Context) (uint64, error)
	counters func(ctx context.Context) ([]net.IOCountersStat, error)
	heat     heat
	graphics *graphics.Cards

	logger *slog.Logger

	mutex     sync.Mutex
	startedAt time.Time
	traffic   traffic
	problem   string
}

func New(logger *slog.Logger) *Meter {
	return &Meter{
		logger:    logger,
		computer:  processes.ReadComputer,
		uptime:    host.UptimeWithContext,
		counters:  countCards,
		heat:      heat{ask: thermometer()},
		graphics:  graphics.New(),
		startedAt: time.Now(),
	}
}

func (m *Meter) Answer(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.VitalsRequest
	if err := json.Unmarshal(body, &asked); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the question about the state of this computer is not valid")
	}
	read := m.read(ctx)
	if asked.Graphics {
		read.Graphics = m.graphics.Read(ctx)
	}
	return read, nil
}

func (m *Meter) read(ctx context.Context) nodelink.Vitals {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	computer, computerProblem := m.computer(ctx)
	read := nodelink.Vitals{CountedSince: m.startedAt.UTC(), AtMillis: clock.AwakeSince(m.startedAt).Milliseconds()}
	if computerProblem == nil {
		read.Processor = &nodelink.ProcessorVitals{
			Count: computer.Processors, BusyMillis: computer.Busy.Milliseconds(), RestedMillis: computer.Rested.Milliseconds(),
		}
		if computer.Memory > 0 {
			read.Memory = &nodelink.MemoryVitals{UsedBytes: computer.MemoryInUse, TotalBytes: computer.Memory}
		}
	}
	counters, networkProblem := m.counters(ctx)
	if networkProblem == nil && len(counters) > 0 {
		m.traffic.add(counters)
		read.Network = &nodelink.NetworkVitals{ReceivedBytes: m.traffic.received, SentBytes: m.traffic.sent}
	}
	seconds, uptimeProblem := m.uptime(ctx)
	if uptimeProblem == nil && seconds <= math.MaxInt64 {
		read.UptimeSeconds = int64(seconds)
	}
	read.Temperature = m.heat.read(ctx)
	m.note(ctx, errors.Join(
		about("read the processor and the memory", computerProblem),
		about("read the network cards", networkProblem),
		about("read how long the computer runs", uptimeProblem),
	))
	return read
}

func (m *Meter) note(ctx context.Context, problem error) {
	if ctx.Err() != nil {
		return
	}
	text := ""
	if problem != nil {
		text = problem.Error()
	}
	if text != "" && text != m.problem {
		m.logger.Warn("a part of the state of this computer cannot be read", "error", problem)
	}
	m.problem = text
}

func about(what string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", what, err)
}

type stat = sensors.TemperatureStat
