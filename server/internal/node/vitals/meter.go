package vitals

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/sensors"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Meter struct {
	computer func(ctx context.Context) (processes.Computer, error)
	uptime   func(ctx context.Context) (uint64, error)
	counters func(ctx context.Context) ([]net.IOCountersStat, error)
	heat     heat

	mutex     sync.Mutex
	startedAt time.Time
	traffic   traffic
}

func New() *Meter {
	return &Meter{
		computer:  processes.ReadComputer,
		uptime:    host.UptimeWithContext,
		counters:  countCards,
		heat:      heat{ask: temperatures},
		startedAt: time.Now(),
	}
}

func (m *Meter) Read(ctx context.Context) (nodelink.Vitals, error) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	computer, computerProblem := m.computer(ctx)
	read := nodelink.Vitals{CountedSince: m.startedAt.UTC(), AtMillis: time.Since(m.startedAt).Milliseconds()}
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
	return read, errors.Join(
		computerProblem,
		about("read the network cards", networkProblem),
		about("read how long the computer runs", uptimeProblem),
	)
}

func about(what string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", what, err)
}

type stat = sensors.TemperatureStat
