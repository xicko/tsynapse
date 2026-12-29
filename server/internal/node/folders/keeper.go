package folders

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	usualPort     = 22000
	firstRetry    = 5 * time.Second
	lastRetry     = 30 * time.Minute
	hubPatience   = time.Minute
	lookAgain     = time.Minute
	longestReason = 300
)

type keeper struct {
	base      string
	rules     rules
	pin       pinned
	source    source
	network   network
	addresses func(ctx context.Context) ([]netip.Addr, error)
	logger    *slog.Logger
	root      *os.Root

	firstRetry  time.Duration
	hubPatience time.Duration
	lookAgain   time.Duration

	hasMark func(full string) bool
	looks   sync.Map

	news chan struct{}
	told chan struct{}

	mutex  sync.Mutex
	state  state
	report *nodelink.FoldersReport
	live   *live

	engine  *engine
	hasGone bool
}

func (k *keeper) want(folders []nodelink.WantedFolder) error {
	defer poke.Send(k.news)
	return k.change(func(state *state) { state.Wanted, state.Rests = usable(folders), false })
}

func (k *keeper) rest() error {
	defer poke.Send(k.news)
	return k.change(func(state *state) { state.Rests = true })
}

func (k *keeper) change(change func(state *state)) error {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	before := k.state
	before.Kept = maps.Clone(before.Kept)
	change(&k.state)
	if reflect.DeepEqual(before, k.state) {
		return nil
	}
	return k.state.save(k.root)
}

func (k *keeper) current() state {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	copied := k.state
	copied.Kept = maps.Clone(copied.Kept)
	return copied
}

func (k *keeper) reported() (nodelink.FoldersReport, bool) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	if k.report == nil {
		return nodelink.FoldersReport{}, false
	}
	return *k.report, true
}

func (k *keeper) tell(report nodelink.FoldersReport) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	if report.EngineID == "" {
		k.live = nil
	}
	if k.report == nil || !reflect.DeepEqual(*k.report, report) {
		k.report = &report
		poke.Send(k.told)
	}
}

func (k *keeper) keep(ctx context.Context) {
	defer k.stopEngine()
	k.askFirst(ctx)
	retry := k.firstRetry
	for ctx.Err() == nil {
		began := time.Now()
		err := k.settle(ctx)
		if err != nil && ctx.Err() == nil {
			k.logger.Warn("the folders are not synced for now", "reason", reasonOf(err), "again", retry)
			k.tell(nodelink.FoldersReport{Problem: reasonOf(err)})
		}
		if err == nil && k.waitForNews(ctx) {
			if clock.AwakeSince(began) > lastRetry {
				retry = k.firstRetry
			}
			continue
		}
		k.pause(ctx, retry)
		retry = min(2*retry, lastRetry)
	}
}

func (k *keeper) askFirst(ctx context.Context) {
	if err := endLeftover(ctx, k.base); err != nil {
		k.logger.Warn("end the program that synced folders before", "reason", reasonOf(err))
	}
	k.pause(ctx, k.hubPatience)
}

func (k *keeper) waitForNews(ctx context.Context) (goesOn bool) {
	var ended <-chan struct{}
	if k.engine != nil {
		ended = k.engine.ended
	}
	var lookAgain <-chan time.Time
	if k.hasGone {
		lookAgain = time.After(k.lookAgain)
	}
	select {
	case <-ctx.Done():
		return true
	case <-k.news:
		return true
	case <-lookAgain:
		return true
	case <-ended:
	}
	k.engine = nil
	k.logger.Warn("the program that syncs folders ended by itself")
	k.tell(nodelink.FoldersReport{Problem: errEnded.Error()})
	return false
}

func (k *keeper) pause(ctx context.Context, wait time.Duration) {
	select {
	case <-ctx.Done():
	case <-k.news:
	case <-time.After(wait):
	}
}

func (k *keeper) settle(ctx context.Context) error {
	if k.engine != nil && k.engine.hasEnded() {
		k.engine = nil
	}
	if k.engine == nil {
		if err := endLeftover(ctx, k.base); err != nil {
			return err
		}
	}
	k.hasGone = false
	now := k.current()
	if now.Rests {
		k.stopEngine()
		k.tell(nodelink.FoldersReport{})
		return nil
	}
	if len(now.Wanted) == 0 {
		return k.finish(ctx)
	}
	if k.engine == nil {
		if err := k.begin(ctx, len(now.Wanted)); err != nil {
			return err
		}
	}
	if now.Lost {
		if err := k.recall(ctx); err != nil {
			return err
		}
	}
	if err := k.release(ctx, now.Wanted); err != nil {
		return err
	}
	listensAt, err := k.listeningPlace(ctx, now)
	if err != nil {
		return err
	}
	next := k.plan(ctx, now.Wanted)
	next.setup.options = listeningAt(listensAt)
	next.report.Port = int(listensAt.Port())
	if err := k.engine.apply(ctx, next.setup); err != nil {
		return err
	}
	k.show(next.live)
	k.tell(next.report)
	return nil
}

func (k *keeper) begin(ctx context.Context, folders int) error {
	program, err := k.source.program(ctx, k.pin, k.base)
	if err != nil {
		return err
	}
	if k.engine, err = startEngine(ctx, program, k.base); err != nil {
		return err
	}
	k.logger.Info("folders are synced", "version", k.pin.version, "folders", folders)
	return nil
}

type plan struct {
	setup  setup
	live   live
	report nodelink.FoldersReport
}

func (k *keeper) plan(ctx context.Context, folders []nodelink.WantedFolder) plan {
	made := plan{
		setup:  setup{folders: []folder{}},
		live:   live{client: k.engine.client},
		report: nodelink.FoldersReport{EngineID: k.engine.id},
	}
	for _, one := range folders {
		full, isPaused, err := k.take(ctx, one)
		told := nodelink.FolderReport{ID: one.ID, Joining: one.Joining}
		if err != nil {
			told.Problem = reasonOf(err)
			k.hasGone = k.hasGone || errors.Is(err, errGone)
		}
		made.report.Folders = append(made.report.Folders, told)
		if full == "" {
			continue
		}
		peers := k.addPeers(&made.setup, one.Peers)
		made.setup.folders = append(made.setup.folders, equalFolder(one.ID, one.Name, full, append([]string{k.engine.id}, peers...), isPaused))
		made.live.folders = append(made.live.folders, liveFolder{id: one.ID, joining: one.Joining, isPaused: isPaused, peers: peers})
	}
	made.live.devices = made.setup.devices
	return made
}

func (k *keeper) addPeers(wanted *setup, peers []nodelink.FolderPeer) (engines []string) {
	for _, peer := range peers {
		if peer.EngineID == k.engine.id {
			continue
		}
		engines = append(engines, peer.EngineID)
		if !slices.ContainsFunc(wanted.devices, func(known device) bool { return known.ID == peer.EngineID }) {
			wanted.devices = append(wanted.devices, k.network.peer(peer.EngineID, peer.Name, peer.Address))
		}
	}
	return engines
}

func (k *keeper) recall(ctx context.Context) error {
	var held []struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	}
	if err := k.engine.call(ctx, http.MethodGet, "config/folders", nil, &held); err != nil {
		return err
	}
	return k.change(func(state *state) {
		for _, one := range held {
			state.Kept[one.ID] = kept{Path: one.Path}
		}
		state.Lost = false
	})
}

func (k *keeper) finish(ctx context.Context) error {
	if err := k.release(ctx, nil); err != nil {
		return err
	}
	k.stopEngine()
	k.tell(nodelink.FoldersReport{})
	return nil
}

func (k *keeper) letGo(ctx context.Context) error {
	ended := endLeftover(ctx, k.base)
	if err := k.open(); err != nil {
		return errors.Join(ended, err)
	}
	return errors.Join(ended, k.release(ctx, nil), k.root.Close())
}

func (k *keeper) stopEngine() {
	if k.engine != nil {
		k.engine.stop()
		k.engine = nil
	}
}

func (k *keeper) take(ctx context.Context, wanted nodelink.WantedFolder) (full string, isPaused bool, err error) {
	if held, isKept := k.current().Kept[wanted.ID]; isKept {
		at, err := k.rules.find(wanted.Name, held.Path)
		if err != nil {
			return k.lastPlace(held), true, err
		}
		if !k.hasMark(at.full) {
			return at.full, true, errGone
		}
		if err := guard(at.full); err != nil {
			return at.full, true, err
		}
		return at.full, false, nil
	}
	at, err := k.rules.find(wanted.Name, wanted.Path)
	if err != nil {
		return "", false, err
	}
	if k.overlaps(wanted.ID, at.full) {
		return "", false, errOverlaps
	}
	place, err := survey(ctx, at, "")
	if err != nil {
		return "", false, err
	}
	if place.Files > 0 && !wanted.MayHoldFiles {
		return "", false, errHoldsFiles
	}
	if err := prepare(at.full); err != nil {
		return "", false, err
	}
	return at.full, false, k.change(func(state *state) { state.Kept[wanted.ID] = kept{Path: at.shown, Joining: wanted.Joining} })
}

func isMarked(full string) bool {
	entry, err := os.Stat(filepath.Join(full, marker))
	return err == nil && entry.IsDir()
}

func (k *keeper) lookWhetherGone(id string) {
	held, isKept := k.current().Kept[id]
	if !isKept {
		return
	}
	if _, isLooking := k.looks.LoadOrStore(id, true); isLooking {
		return
	}
	go func() {
		defer k.looks.Delete(id)
		if !k.hasMark(k.lastPlace(held)) {
			poke.Send(k.news)
		}
	}()
}

func (k *keeper) lastPlace(held kept) string {
	if at, err := k.rules.find("", held.Path); err == nil {
		return at.full
	}
	return k.rules.absolute(held.Path)
}

func (k *keeper) markOf(id, full string) string {
	held, isKept := k.current().Kept[id]
	if !isKept || k.lastPlace(held) != full {
		return ""
	}
	return filepath.Join(full, marker)
}

func (k *keeper) overlaps(id, full string) bool {
	for other, held := range k.current().Kept {
		if other != id && overlap(k.lastPlace(held), full) {
			return true
		}
	}
	return false
}

func prepare(full string) error {
	if err := os.MkdirAll(full, privateFolder); err != nil {
		return err
	}
	root, err := os.OpenRoot(full)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	if err := root.MkdirAll(marker, privateFolder); err != nil {
		return err
	}
	return keepOut(root)
}

func guard(full string) error {
	root, err := os.OpenRoot(full)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	return keepOut(root)
}

func (k *keeper) release(ctx context.Context, wanted []nodelink.WantedFolder) error {
	held := k.current().Kept
	stays := func(id string) bool {
		return slices.ContainsFunc(wanted, func(folder nodelink.WantedFolder) bool {
			known, isKept := held[id]
			return isKept && folder.ID == id && folder.Joining == known.Joining
		})
	}
	if k.engine != nil {
		if err := k.engine.takeOut(ctx, "config/folders", stays); err != nil {
			return err
		}
	}
	return k.change(func(state *state) {
		for id, known := range held {
			if !stays(id) {
				forget(k.lastPlace(known))
				delete(state.Kept, id)
			}
		}
	})
}

func forget(full string) {
	root, err := os.OpenRoot(full)
	if err != nil {
		return
	}
	defer func() { _ = root.Close() }()
	_ = takeOurLinesOut(root)
	_ = root.Remove(halfIgnoreFile)
	notes, _ := filepath.Glob(filepath.Join(full, marker, "syncthing-folder-*.txt"))
	for _, note := range notes {
		_ = root.Remove(filepath.Join(marker, filepath.Base(note)))
	}
	_ = root.Remove(marker)
}

func (k *keeper) listeningPlace(ctx context.Context, now state) (netip.AddrPort, error) {
	if k.pin.onlyCallsOut {
		return netip.AddrPort{}, nil
	}
	own, isKnown := k.ownAddress(ctx)
	if !isKnown || now.ListensAt.Addr() == own {
		return now.ListensAt, nil
	}
	chosen, err := freePlace(ctx, own)
	if err != nil {
		return netip.AddrPort{}, err
	}
	return chosen, k.change(func(state *state) { state.ListensAt = chosen })
}

func (k *keeper) ownAddress(ctx context.Context) (own netip.Addr, isKnown bool) {
	addresses, err := k.addresses(ctx)
	if err != nil {
		k.logger.Warn("the address of this computer in the tailnet is not known now", "reason", reasonOf(err))
		return netip.Addr{}, false
	}
	index := slices.IndexFunc(addresses, func(address netip.Addr) bool { return address.Is4() && k.network.has(address) })
	if index < 0 {
		return netip.Addr{}, false
	}
	return addresses[index], true
}

func freePlace(ctx context.Context, address netip.Addr) (netip.AddrPort, error) {
	var problem error
	for _, port := range []uint16{usualPort, 0} {
		listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", netip.AddrPortFrom(address, port).String())
		if err != nil {
			problem = err
			continue
		}
		chosen, err := netip.ParseAddrPort(listener.Addr().String())
		return chosen, errors.Join(err, listener.Close())
	}
	return netip.AddrPort{}, problem
}

func reasonOf(err error) string {
	var known refusal
	var path *os.PathError
	switch {
	case errors.As(err, &known):
		return known.Error()
	case errors.As(err, &path):
		return fmt.Sprintf("this computer cannot use the folder: %s", path.Err)
	}
	return shorten.Bytes(err.Error(), longestReason)
}
