package comeback

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"reflect"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	stateFile = "ran-before.json"
	newEnding = ".new"
	fileMode  = 0o600

	lookEvery   = 5 * time.Minute
	settles     = 5 * time.Minute
	forgotAfter = 7 * 24 * time.Hour
	mostThings  = 100
)

type Kind string

const (
	Service Kind = "service"
	Tmux    Kind = "tmux"
	Port    Kind = "port"
)

type Window struct {
	Name   string `json:"name,omitempty"`
	Folder string `json:"folder,omitempty"`
}

type Thing struct {
	Kind     Kind     `json:"kind"`
	Name     string   `json:"name"`
	OfSystem bool     `json:"ofSystem,omitempty"`
	Port     uint16   `json:"port,omitempty"`
	Windows  []Window `json:"windows,omitempty"`
}

func (t Thing) ID() string {
	switch {
	case t.Kind == Port:
		return string(t.Kind) + ":" + strconv.Itoa(int(t.Port))
	case t.OfSystem:
		return string(t.Kind) + ":system:" + t.Name
	default:
		return string(t.Kind) + ":" + t.Name
	}
}

type Missing struct {
	Since  time.Time
	Things []Thing
}

type state struct {
	Start     string    `json:"start"`
	Runs      []Thing   `json:"runs,omitempty"`
	Awaited   []Thing   `json:"awaited,omitempty"`
	AwaitedAt time.Time `json:"awaitedAt,omitzero"`
	Settled   []Kind    `json:"settled,omitempty"`
}

type Lister func(ctx context.Context) ([]Thing, error)

type Keeper struct {
	folder   string
	logger   *slog.Logger
	start    func() (string, error)
	listers  map[Kind]Lister
	starters map[Kind]starter
	now      func() time.Time
	every    time.Duration
	settles  time.Duration
	problem  string

	looking  sync.Mutex
	seenOnce map[string]bool

	mutex   sync.Mutex
	state   state
	changes chan struct{}
}

func New(stateFolder string, logger *slog.Logger) *Keeper {
	return &Keeper{
		folder: stateFolder, logger: logger, start: startOfComputer, listers: listers(),
		starters: map[Kind]starter{Service: startService, Tmux: startSession},
		now:      time.Now, every: lookEvery, settles: settles, changes: make(chan struct{}, 1),
	}
}

func (k *Keeper) Missing() Missing {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	return Missing{Since: k.state.AwaitedAt, Things: k.state.missing()}
}

func (k *Keeper) Changes() <-chan struct{} { return k.changes }

func (k *Keeper) Forget(id string) error {
	return k.change(func(now *state) {
		now.Awaited = slices.DeleteFunc(slices.Clone(now.Awaited), func(one Thing) bool { return one.ID() == id })
	})
}

func (k *Keeper) Run(ctx context.Context) {
	if err := k.begin(); err != nil {
		k.logger.Warn("nobody notes what runs on this computer", "error", err)
		return
	}
	wait := k.settles
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		k.note(ctx, k.look(ctx))
		wait = k.every
	}
}

func (k *Keeper) note(ctx context.Context, err error) {
	if ctx.Err() != nil {
		return
	}
	problem := ""
	if err != nil {
		problem = err.Error()
	}
	if problem != k.problem && err != nil {
		k.logger.Warn("not all that runs on this computer is known", "error", err)
	}
	k.problem = problem
}

func (k *Keeper) begin() error {
	start, err := k.start()
	if err != nil {
		return fmt.Errorf("find out when this computer started: %w", err)
	}
	before, err := k.read()
	if err != nil {
		k.logger.Warn("what ran before is not known", "error", err)
	}
	if before.Start == start || before.Start == "" {
		before.Start = start
		return k.change(func(now *state) { *now = before })
	}
	return k.change(func(now *state) {
		*now = state{Start: start, Awaited: together(before.Runs, before.Awaited), AwaitedAt: k.now()}
	})
}

func (k *Keeper) look(ctx context.Context) error {
	k.looking.Lock()
	defer k.looking.Unlock()
	k.mutex.Lock()
	known := k.state
	k.mutex.Unlock()
	var runs []Thing
	var settled []Kind
	var problems error
	for _, kind := range slices.Sorted(maps.Keys(k.listers)) {
		found, err := k.listers[kind](ctx)
		if err != nil {
			problems = errors.Join(problems, fmt.Errorf("list each %s: %w", kind, err))
			found = slices.DeleteFunc(slices.Clone(known.Runs), func(one Thing) bool { return one.Kind != kind })
		}
		if err == nil || slices.Contains(known.Settled, kind) {
			settled = append(settled, kind)
		}
		runs = append(runs, found...)
	}
	runs = k.lasting(runs, idsOf(known.Runs, known.Awaited))
	there := idsOf(runs)
	return errors.Join(problems, k.change(func(now *state) {
		now.Runs, now.Settled = runs, settled
		isOld := k.now().Sub(now.AwaitedAt) > forgotAfter
		now.Awaited = slices.DeleteFunc(slices.Clone(now.Awaited), func(one Thing) bool { return isOld || there[one.ID()] })
	}))
}

func (k *Keeper) lasting(found []Thing, known map[string]bool) []Thing {
	seen := idsOf(found)
	found = slices.DeleteFunc(found, func(one Thing) bool {
		return !k.seenOnce[one.ID()] && !known[one.ID()]
	})
	k.seenOnce = seen
	slices.SortFunc(found, func(a, b Thing) int { return cmp.Compare(a.ID(), b.ID()) })
	return found[:min(len(found), mostThings)]
}

func (k *Keeper) change(how func(now *state)) error {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	before := k.state
	how(&k.state)
	if !maps.Equal(idsOf(before.missing()), idsOf(k.state.missing())) {
		poke.Send(k.changes)
	}
	if reflect.DeepEqual(before, k.state) {
		return nil
	}
	return k.write()
}

func (s state) missing() []Thing {
	return slices.DeleteFunc(slices.Clone(s.Awaited), func(one Thing) bool { return !slices.Contains(s.Settled, one.Kind) })
}

func idsOf(lists ...[]Thing) map[string]bool {
	ids := map[string]bool{}
	for _, things := range lists {
		for _, one := range things {
			ids[one.ID()] = true
		}
	}
	return ids
}

func together(first, second []Thing) []Thing {
	known := idsOf(first)
	return slices.Concat(first, slices.DeleteFunc(slices.Clone(second), func(one Thing) bool { return known[one.ID()] }))
}

func (k *Keeper) read() (known state, err error) {
	folder, err := os.OpenRoot(k.folder)
	if err != nil {
		return state{}, fmt.Errorf("open what ran before: %w", err)
	}
	defer func() { _ = folder.Close() }()
	content, err := folder.ReadFile(stateFile)
	if errors.Is(err, fs.ErrNotExist) {
		return state{}, nil
	}
	if err == nil {
		err = json.Unmarshal(content, &known)
	}
	if err != nil {
		return state{}, fmt.Errorf("read what ran before: %w", err)
	}
	return known, nil
}

func (k *Keeper) write() error {
	content, err := json.Marshal(k.state)
	if err != nil {
		return fmt.Errorf("describe what runs: %w", err)
	}
	folder, err := os.OpenRoot(k.folder)
	if err != nil {
		return fmt.Errorf("keep what runs: %w", err)
	}
	defer func() { _ = folder.Close() }()
	if err := folder.WriteFile(stateFile+newEnding, content, fileMode); err != nil {
		return fmt.Errorf("keep what runs: %w", err)
	}
	if err := folder.Rename(stateFile+newEnding, stateFile); err != nil {
		return fmt.Errorf("keep what runs: %w", err)
	}
	return nil
}
