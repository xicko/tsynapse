package vitals

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/vitals/store"
)

const (
	askTimeout = 6 * time.Second

	keepFor     = 7 * 24 * time.Hour
	keepAtMost  = 200_000
	cleanEvery  = time.Hour
	askedAtOnce = 16

	onlyOwner = "only its owner can see how busy this computer is"
)

type Service struct {
	queries *store.Queries
	nodes   core.Nodes
	devices core.Devices
	audit   core.Audit
	logger  *slog.Logger
	now     func() time.Time

	requireOwner func(ctx context.Context, deviceID, refusal string) error

	startedAt time.Time
	ended     map[string]nodelink.Vitals

	mutex     sync.Mutex
	computers map[string]*computer
	moments   map[string][]moment
	notBack   map[string]nodelink.NotBack
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		queries:   store.New(dependencies.Database),
		nodes:     dependencies.Nodes,
		devices:   dependencies.Devices,
		audit:     dependencies.Audit,
		logger:    dependencies.Logger,
		now:       dependencies.Now,
		startedAt: dependencies.Now(),
		computers: map[string]*computer{},
		moments:   map[string][]moment{},
		notBack:   map[string]nodelink.NotBack{},
		ended:     map[string]nodelink.Vitals{},

		requireOwner: dependencies.RequireOwner,
	}
}

func (s *Service) Run(ctx context.Context) error {
	var cleaned time.Time
	for {
		now := s.now()
		if now.Sub(cleaned).Abs() >= cleanEvery {
			cleaned = now
			s.report(ctx, "delete old minutes of computers", s.clean(ctx, now))
		}
		next := now.Truncate(time.Minute).Add(time.Minute)
		if !tstime.Sleep(ctx, next.Sub(now)) {
			return ctx.Err()
		}
		s.report(ctx, "keep a minute of the computers", s.keep(ctx, next))
	}
}

func (s *Service) report(ctx context.Context, what string, err error) {
	if err != nil && ctx.Err() == nil {
		s.logger.Error(what, "error", err)
	}
}

func (s *Service) clean(ctx context.Context, now time.Time) error {
	return s.queries.DeleteOldMinutes(ctx, store.DeleteOldMinutesParams{KeptFrom: now.Add(-keepFor), AtMost: keepAtMost})
}

func (s *Service) keep(ctx context.Context, minute time.Time) error {
	linked := s.nodes.NodeIDs()
	told := make([]*nodelink.Vitals, len(linked))
	group := errgroup.Group{}
	group.SetLimit(askedAtOnce)
	for place, nodeID := range linked {
		group.Go(func() error {
			answer, err := s.ask(ctx, nodeID, nodelink.VitalsRequest{})
			if err == nil {
				told[place] = &answer
			}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return err
	}
	ended := make(map[string]nodelink.Vitals, len(linked))
	var problems error
	for place, nodeID := range linked {
		if told[place] == nil {
			continue
		}
		ended[nodeID] = *told[place]
		read := between(s.ended[nodeID], *told[place])
		s.feel(nodeID, minute, read)
		if err := s.queries.SaveMinute(ctx, rowOf(nodeID, minute, read)); err != nil {
			problems = errors.Join(problems, fmt.Errorf("save a minute of %s: %w", nodeID, err))
		}
	}
	s.ended = ended
	return problems
}

func rowOf(deviceID string, minute time.Time, read ComputerVitals) store.SaveMinuteParams {
	row := store.SaveMinuteParams{DeviceID: deviceID, Minute: minute.UTC()}
	if read.Processor != nil {
		row.Processor = share(read.Processor.Percent)
	}
	if memory := read.Memory; memory != nil && memory.TotalBytes > 0 {
		row.Memory = share(tenths(wholeComputer * float64(memory.UsedBytes) / float64(memory.TotalBytes)))
	}
	if read.Temperature != nil {
		row.Temperature = share(read.Temperature.Celsius)
	}
	if read.Network != nil {
		row.ReceivedPerSecond, row.SentPerSecond = &read.Network.ReceivedPerSecond, &read.Network.SentPerSecond
	}
	return row
}

func share(value float64) *float32 {
	small := float32(value)
	return &small
}

func meanShare(mean float64) *float32 {
	if math.IsNaN(mean) {
		return nil
	}
	return share(tenths(mean))
}

func meanBytes(mean float64) *int64 {
	if math.IsNaN(mean) {
		return nil
	}
	whole := int64(math.Round(mean))
	return &whole
}

func (s *Service) ask(ctx context.Context, nodeID string, wish nodelink.VitalsRequest) (told nodelink.Vitals, err error) {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	err = s.nodes.Call(ctx, nodeID, nodelink.MethodVitals, wish, &told)
	return told, err
}

func (s *Service) live(ctx context.Context, input *vitalsInput) (*core.Output[ComputerVitals], error) {
	if err := s.requireOwner(ctx, input.DeviceID, onlyOwner); err != nil {
		return nil, err
	}
	asked := func(ctx context.Context) (nodelink.Vitals, error) {
		return s.ask(ctx, input.DeviceID, nodelink.VitalsRequest{Graphics: true})
	}
	read, err := s.computer(input.DeviceID).read(ctx, asked, s.now)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, core.Problem(http.StatusConflict, problemTooOld, "tsynapse on this computer is too old to measure")
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	return &core.Output[ComputerVitals]{Body: read}, nil
}

func (s *Service) computer(deviceID string) *computer {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	known := s.computers[deviceID]
	if known == nil {
		known = &computer{}
		s.computers[deviceID] = known
	}
	return known
}

func (s *Service) history(ctx context.Context, input *historyInput) (*core.Output[VitalHistory], error) {
	if err := s.requireOwner(ctx, input.DeviceID, onlyOwner); err != nil {
		return nil, err
	}
	from, until := input.Until(s.now())
	rows, err := s.queries.ListSteps(ctx, store.ListStepsParams{DeviceID: input.DeviceID, After: from, Until: until, StepSeconds: input.StepLength().Seconds()})
	if err != nil {
		return nil, fmt.Errorf("list the minutes of a computer: %w", err)
	}
	kept := VitalHistory{From: from, Until: until, Items: make([]VitalMinute, 0, len(rows))}
	for _, row := range rows {
		kept.Items = append(kept.Items, VitalMinute{
			Minute: row.LastMinute.UTC(), Processor: meanShare(row.Processor), Memory: meanShare(row.Memory), Temperature: meanShare(row.Temperature),
			ReceivedPerSecond: meanBytes(row.ReceivedPerSecond), SentPerSecond: meanBytes(row.SentPerSecond),
		})
	}
	return &core.Output[VitalHistory]{Body: kept}, nil
}
