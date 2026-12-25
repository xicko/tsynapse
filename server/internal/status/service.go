package status

import (
	"context"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/status/store"
	"github.com/xicko/tsynapse/server/internal/version"
)

const largestTables = 8

type Computers interface {
	LinkedComputers(ctx context.Context) ([]core.LinkedComputer, error)
}

type Notifications interface {
	LastReports(ctx context.Context) (map[string]time.Time, error)
}

type Push interface {
	Ways(ctx context.Context) []core.PushWay
}

type Backups interface {
	LastBackup(ctx context.Context) (time.Time, error)
	StoredBytes(ctx context.Context) (int64, error)
}

type Sources struct {
	Computers     Computers
	Notifications Notifications
	Push          Push
	Backups       Backups
}

type Service struct {
	dependencies core.Dependencies
	sources      Sources
	queries      *store.Queries
	startedAt    time.Time
	measure      func(directory string) (diskspace.Space, error)
}

func New(dependencies core.Dependencies, sources Sources) *Service {
	return &Service{
		dependencies: dependencies,
		sources:      sources,
		queries:      store.New(dependencies.Database),
		startedAt:    dependencies.Now().UTC(),
		measure:      diskspace.Measure,
	}
}

func (s *Service) Run(context.Context) error { return nil }

func (s *Service) get(ctx context.Context, _ *core.Empty) (*core.Output[HubStatus], error) {
	current := HubStatus{Version: version.Current(), StartedAt: s.startedAt, Push: s.push(ctx)}
	if measured, err := s.measure(s.dependencies.Config.FilesDir); err == nil {
		current.Disk = &HubDisk{FreeBytes: measured.Free, TotalBytes: measured.Total}
	}
	var err error
	if current.Database, current.Storage, err = s.database(ctx); err != nil {
		return nil, err
	}
	if last, err := s.sources.Backups.LastBackup(ctx); err == nil {
		current.LastBackupAt = known(last)
	} else {
		s.dependencies.Logger.WarnContext(ctx, "read when the last backup was made", "error", err)
	}
	if current.Computers, err = s.computers(ctx); err != nil {
		return nil, err
	}
	if current.Devices, err = s.devices(ctx); err != nil {
		return nil, err
	}
	current.Text = textOf(current, s.dependencies.Now())
	return &core.Output[HubStatus]{Body: current}, nil
}

func (s *Service) database(ctx context.Context) (HubDatabase, []HubStorage, error) {
	size, err := s.queries.MeasureDatabase(ctx)
	if err != nil {
		return HubDatabase{}, nil, fmt.Errorf("measure the database: %w", err)
	}
	tables, err := s.queries.ListTables(ctx)
	if err != nil {
		return HubDatabase{}, nil, fmt.Errorf("measure the tables: %w", err)
	}
	storage, err := s.storage(ctx, size, tables)
	if err != nil {
		return HubDatabase{}, nil, err
	}
	largest := make([]DatabaseTable, 0, largestTables)
	for _, table := range tables[:min(len(tables), largestTables)] {
		largest = append(largest, DatabaseTable{Name: table.Name, SizeBytes: table.SizeBytes})
	}
	connections := s.dependencies.Database.Stat()
	return HubDatabase{
		SizeBytes:       size,
		Connections:     connections.AcquiredConns(),
		MostConnections: connections.MaxConns(),
		LargestTables:   largest,
	}, storage, nil
}

func (s *Service) push(ctx context.Context) []PushWay {
	ways := []PushWay{}
	for _, way := range s.sources.Push.Ways(ctx) {
		ways = append(ways, PushWay{Name: way.Name, State: string(way.State), WorkedAt: known(way.WorkedAt)})
	}
	return ways
}

func (s *Service) computers(ctx context.Context) ([]HubComputer, error) {
	linked, err := s.sources.Computers.LinkedComputers(ctx)
	if err != nil {
		return nil, err
	}
	computers := make([]HubComputer, 0, len(linked))
	for _, computer := range linked {
		computers = append(computers, HubComputer{DeviceID: computer.DeviceID, Name: computer.Name, Version: computer.Version, Linked: computer.IsLinked})
	}
	return computers, nil
}

func (s *Service) devices(ctx context.Context) ([]HubDevice, error) {
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		return nil, err
	}
	reports, err := s.sources.Notifications.LastReports(ctx)
	if err != nil {
		return nil, err
	}
	told := []HubDevice{}
	for _, device := range devices {
		notificationsAt := reports[device.ID]
		if device.AppVersion == "" && device.HeardAt.IsZero() && device.BatteryAt.IsZero() && notificationsAt.IsZero() {
			continue
		}
		told = append(told, HubDevice{
			DeviceID:        device.ID,
			Name:            device.DisplayName(),
			Online:          device.Online,
			AppVersion:      device.AppVersion,
			HeardAt:         known(device.HeardAt),
			BatteryAt:       known(device.BatteryAt),
			NotificationsAt: known(notificationsAt),
		})
	}
	return told, nil
}

func known(at time.Time) *time.Time {
	if at.IsZero() {
		return nil
	}
	return new(at.UTC())
}
