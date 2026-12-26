package packages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/singleflight"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/packages/store"
)

const (
	patience      = 4*time.Minute + 10*time.Second
	lookEvery     = 15 * time.Minute
	readAgain     = 7 * 24 * time.Hour
	tryAgain      = 24 * time.Hour
	keptWhenGone  = 90 * 24 * time.Hour
	keptInSilence = 365 * 24 * time.Hour
	longestReason = 200

	isGone   = "this package manager is not on the computer any more"
	noneLeft = "none of them is on the computer any more"
)

var errOlderNode = core.Problem(http.StatusConflict, "packages:older-node", "the computer runs an older version of tsyn, which cannot tell its programs")

type Service struct {
	queries *store.Queries
	nodes   core.Nodes
	devices core.Devices
	audit   core.Audit
	logger  *slog.Logger
	now     func() time.Time
	reading singleflight.Group

	mutex  sync.Mutex
	failed map[string]time.Time
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		queries: store.New(dependencies.Database),
		nodes:   dependencies.Nodes,
		devices: dependencies.Devices,
		audit:   dependencies.Audit,
		logger:  dependencies.Logger,
		now:     dependencies.Now,
		failed:  map[string]time.Time{},
	}
}

func (s *Service) get(ctx context.Context, input *DeviceInput) (*core.Output[DevicePackages], error) {
	if err := onlyForAPerson(ctx); err != nil {
		return nil, err
	}
	kept, err := s.kept(ctx, input.DeviceID)
	if err != nil {
		return nil, err
	}
	if kept.ReadAt == nil {
		if _, err := s.devices.Find(ctx, input.DeviceID); errors.Is(err, core.ErrNotFound) {
			return nil, huma.Error404NotFound("the device is not known")
		} else if err != nil {
			return nil, err
		}
	}
	return &core.Output[DevicePackages]{Body: kept.withOthersApart()}, nil
}

func (s *Service) readNow(ctx context.Context, input *DeviceInput) (*core.Output[DevicePackages], error) {
	if err := onlyForAPerson(ctx); err != nil {
		return nil, err
	}
	read, err := s.read(ctx, input.DeviceID)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, errOlderNode
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	return &core.Output[DevicePackages]{Body: read.withOthersApart()}, nil
}

func onlyForAPerson(ctx context.Context) error {
	caller, found := identity.FromContext(ctx)
	if !found {
		return huma.Error401Unauthorized("the caller is unknown")
	}
	if caller.Login == "" {
		return huma.Error403Forbidden("the programs of a computer belong to a person, and this device has no login")
	}
	return nil
}

func (s *Service) kept(ctx context.Context, nodeID string) (DevicePackages, error) {
	kept := DevicePackages{Items: []PackageList{}}
	row, err := s.queries.FindLists(ctx, nodeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return kept, nil
	}
	if err != nil {
		return kept, fmt.Errorf("find the programs of a computer: %w", err)
	}
	if err := json.Unmarshal(row.Lists, &kept.Items); err != nil {
		return kept, fmt.Errorf("decode the programs of a computer: %w", err)
	}
	kept.ReadAt = &row.ReadAt
	return kept, nil
}

func (s *Service) read(ctx context.Context, nodeID string) (DevicePackages, error) {
	answers := s.reading.DoChan(nodeID, func() (any, error) {
		asking, cancel := context.WithTimeout(context.WithoutCancel(ctx), patience)
		defer cancel()
		return s.ask(asking, nodeID)
	})
	select {
	case <-ctx.Done():
		return DevicePackages{}, ctx.Err()
	case answer := <-answers:
		read, _ := answer.Val.(DevicePackages)
		return read, answer.Err
	}
}

func (s *Service) ask(ctx context.Context, nodeID string) (DevicePackages, error) {
	var told nodelink.PackageLists
	if err := s.nodes.Call(ctx, nodeID, nodelink.MethodPackages, struct{}{}, &told); err != nil {
		return DevicePackages{}, err
	}
	before, err := s.kept(ctx, nodeID)
	if err != nil {
		return DevicePackages{}, err
	}
	now := s.now().UTC().Truncate(time.Microsecond)
	read := DevicePackages{Items: merge(before.Items, told.Lists, now), ReadAt: &now}
	encoded, err := json.Marshal(read.Items)
	if err != nil {
		return DevicePackages{}, fmt.Errorf("encode the programs of a computer: %w", err)
	}
	if err := s.queries.SaveLists(ctx, store.SaveListsParams{NodeID: nodeID, Lists: encoded, ReadAt: now}); err != nil {
		return DevicePackages{}, fmt.Errorf("keep the programs of a computer: %w", err)
	}
	return read, nil
}

func merge(before []PackageList, told []nodelink.PackageList, now time.Time) []PackageList {
	merged := []PackageList{}
	for _, list := range told {
		if !list.Manager.IsKnown() || slices.ContainsFunc(merged, isOf(string(list.Manager))) {
			continue
		}
		fresh := PackageList{Manager: string(list.Manager), Packages: namesIn(list), ReadAt: now, Problem: shortened(list.Problem)}
		if at := slices.IndexFunc(before, isOf(fresh.Manager)); at >= 0 && fresh.Problem != "" && len(fresh.Packages) == 0 {
			fresh.Packages, fresh.ReadAt = before[at].Packages, before[at].ReadAt
		}
		merged = append(merged, fresh)
	}
	for _, list := range before {
		if !slices.ContainsFunc(merged, isOf(list.Manager)) && now.Sub(list.ReadAt) < keptWhenGone {
			list.Problem = isGone
			merged = append(merged, list)
		}
	}
	return merged
}

func (d DevicePackages) withOthersApart() DevicePackages {
	isOther := isOf(string(nodelink.ManagerNone))
	at := slices.IndexFunc(d.Items, isOther)
	if at < 0 {
		return d
	}
	list := d.Items[at]
	d.Items = slices.DeleteFunc(slices.Clone(d.Items), isOther)
	d.Others = &OtherPrograms{Names: []string{}, ReadAt: list.ReadAt, Problem: list.Problem}
	if list.Problem == isGone {
		d.Others.Problem = noneLeft
	}
	for _, entry := range list.Packages {
		d.Others.Names = append(d.Others.Names, entry.Name)
	}
	return d
}

func isOf(manager string) func(PackageList) bool {
	return func(list PackageList) bool { return list.Manager == manager }
}

func namesIn(list nodelink.PackageList) []Package {
	names := []Package{}
	for _, told := range list.Packages[:min(len(list.Packages), nodelink.MostPackages)] {
		if told.IsOnlyAName(list.Manager) {
			names = append(names, Package{Name: told.Name, Kind: string(told.Kind), Number: told.Number})
		}
	}
	return names
}

func shortened(reason string) string {
	letters := []rune(reason)
	return string(letters[:min(len(letters), longestReason)])
}
