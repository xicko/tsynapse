package lookout

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	lookWithin = 10 * time.Second

	mostPhones   = 50
	longestLease = time.Hour
	largestOrder = 256 << 10
)

var DefaultPace = Pace{Look: 30 * time.Second, Patience: 5 * time.Minute, AfterStop: 20 * time.Minute}

var projectName = regexp.MustCompile(`^[a-z0-9][a-z0-9.:-]{0,63}$`)

type Pace struct {
	Look      time.Duration
	Patience  time.Duration
	AfterStop time.Duration
}

type Surroundings struct {
	AskHub    func(ctx context.Context) error
	Connected func(ctx context.Context) error
}

type Keeper struct {
	around  Surroundings
	pace    Pace
	client  *http.Client
	google  string
	wall    func() time.Time
	logger  *slog.Logger
	changed chan struct{}
	newly   chan struct{}

	mutex    sync.Mutex
	held     *lease
	isLinked bool
	stopped  bool
	lostAt   time.Time
	backAt   time.Time
	told     []string
}

type lease struct {
	project string
	access  nodelink.Secret
	endsAt  time.Time
	phones  []nodelink.LookoutPhone
}

func New(around Surroundings, pace Pace, logger *slog.Logger) *Keeper {
	return &Keeper{
		around:  around,
		pace:    pace,
		client:  newClient(),
		google:  googleMessages,
		wall:    clock.Now,
		logger:  logger,
		changed: make(chan struct{}, 1),
		newly:   make(chan struct{}, 1),
	}
}

func (k *Keeper) Take(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var order nodelink.Lookout
	if len(body) > largestOrder || json.Unmarshal(body, &order) != nil || !isValid(order) {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the order for the lookout is not valid")
	}
	k.mutex.Lock()
	defer k.mutex.Unlock()
	if order.Access == "" {
		if k.held != nil {
			k.logger.Info("this computer no longer watches over the hub")
		}
		k.held = nil
		return struct{}{}, nil
	}
	if k.held == nil {
		k.logger.Info("this computer watches over the hub", "phones", len(order.Phones))
	}
	k.held = &lease{
		project: order.Project,
		access:  order.Access,
		endsAt:  time.Now().Add(time.Duration(order.LastsSeconds) * time.Second),
		phones:  order.Phones,
	}
	return struct{}{}, nil
}

func isValid(order nodelink.Lookout) bool {
	if order.Access == "" {
		return true
	}
	lasts := time.Duration(order.LastsSeconds) * time.Second
	return projectName.MatchString(order.Project) && lasts > 0 && lasts <= longestLease && len(order.Phones) <= mostPhones &&
		!slices.ContainsFunc(order.Phones, func(phone nodelink.LookoutPhone) bool { return phone.DeviceID == "" || phone.Address == "" })
}

func (k *Keeper) HubLeaves(context.Context, json.RawMessage, *nodelink.Stream) (any, error) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	k.stopped = true
	return struct{}{}, nil
}

func (k *Keeper) Linked() {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	k.isLinked, k.stopped, k.backAt = true, false, k.wall()
	signal(k.changed)
}

func (k *Keeper) Unlinked() {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	k.isLinked = false
	if len(k.told) == 0 {
		k.lostAt = k.wall()
	}
	signal(k.changed)
}

func signal(channel chan struct{}) {
	select {
	case channel <- struct{}{}:
	default:
	}
}

func (k *Keeper) Forget() {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	k.held, k.told = nil, nil
}

func (k *Keeper) Run(ctx context.Context) {
	defer k.Forget()
	for {
		select {
		case <-ctx.Done():
			return
		case <-k.changed:
			k.watch(ctx)
		}
	}
}

func (k *Keeper) watch(ctx context.Context) {
	silentSince := time.Now()
	for k.isNeeded() {
		began, naps := time.Now(), nodelink.WatchNaps(k.wall)
		select {
		case <-ctx.Done():
			return
		case <-k.changed:
			silentSince = time.Now()
			continue
		case <-time.After(k.pace.Look):
		}
		isSilent := k.hubIsSilent(ctx)
		if naps.After(clock.AwakeSince(began)) > 0 || !isSilent {
			silentSince = time.Now()
			continue
		}
		if clock.AwakeSince(silentSince) >= k.patience() {
			k.tellPhones(ctx)
		}
	}
}

func (k *Keeper) isNeeded() bool {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	if k.held != nil && !k.isLinked && clock.AwakeUntil(k.held.endsAt) <= 0 {
		k.logger.Warn("the hub is away for so long that this computer may no longer tell the phones")
		k.held = nil
	}
	return k.held != nil && !k.isLinked
}

func (k *Keeper) patience() time.Duration {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	if k.stopped {
		return k.pace.AfterStop
	}
	return k.pace.Patience
}

func (k *Keeper) hubIsSilent(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, lookWithin)
	defer cancel()
	if err := k.around.Connected(ctx); err != nil {
		return false
	}
	return k.around.AskHub(ctx) != nil
}
