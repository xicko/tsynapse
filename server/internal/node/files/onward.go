package files

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/gathering"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	wishPrefix   = "onward/"
	cameByPrefix = "came/"
	mostOnward   = 1000
)

var errNoCarrier = errors.New("nobody carries files on this computer")

type Came struct {
	Path string
	As   string
}

type Carrier interface {
	Carries() bool
	Carry(ctx context.Context, came []Came, to nodelink.ExplorerSpot) error
}

type onward struct {
	ledger    *ledger
	announcer *announcer
	carrier   Carrier
	logger    *slog.Logger
	gatherer  *gathering.Gatherer[[]carried]
	group     sync.WaitGroup

	mutex   sync.Mutex
	pending map[string]bool
	closed  bool
}

type carried struct {
	record

	file arrived
}

type nobody struct{}

func (nobody) Carries() bool { return false }

func (nobody) Carry(context.Context, []Came, nodelink.ExplorerSpot) error { return errNoCarrier }

func newOnward(stored *ledger, told *announcer, carrier Carrier, logger *slog.Logger) *onward {
	made := &onward{ledger: stored, announcer: told, carrier: carrier, logger: logger, pending: map[string]bool{}}
	made.gatherer = gathering.New(gathering.Pace{Longest: longestWait}, func(_ string, waiting *[]carried) {
		together := *waiting
		*waiting = nil
		made.group.Go(func() { made.carry(together) })
	})
	return made
}

func (o *onward) wish(senderID string, keys []string, to nodelink.ExplorerSpot) {
	keys = slices.Sorted(slices.Values(keys))
	sum := sha256.Sum256([]byte(strings.Join(keys, "\n")))
	o.ledger.remember(record{Key: wishPrefix + transferKey(senderID, hex.EncodeToString(sum[:])), To: &to, Sender: senderID, Wanted: keys})
}

func (l *ledger) wishFor(senderID, key string) *nodelink.ExplorerSpot {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	var latest record
	for _, entry := range l.records {
		if entry.Sender == senderID && slices.Contains(entry.Wanted, key) && entry.SavedAt.After(latest.SavedAt) {
			latest = entry
		}
	}
	return latest.To
}

func (o *onward) add(key, name string, place *placement, file arrived) {
	if place != nil {
		key = strings.TrimPrefix(place.key, groupPrefix)
	}
	to := o.ledger.wishFor(file.senderID, strings.TrimPrefix(key, file.senderID+"/"))
	if to == nil || place != nil && o.ledger.arrivedIn(place.key) < place.count {
		o.announcer.addFile(o.ledger, place, file)
		return
	}
	came := record{Key: cameByPrefix + key, To: to, At: file.name, As: filename.Safe(name)}
	if place != nil {
		o.announcer.withdraw(place.key)
		came.At, came.As = o.ledger.topCalled(place.key), filename.Safe(place.name)
		file.name, file.expected, file.files = came.At, place.count, place.count
	}
	o.ledger.remember(came)
	o.gather(carried{record: came, file: file})
}

func (o *onward) gather(came carried) {
	o.mutex.Lock()
	isNew := !o.closed && !o.pending[came.Key]
	if isNew {
		o.pending[came.Key] = true
	}
	o.mutex.Unlock()
	if !isNew {
		return
	}
	o.gatherer.Add(came.To.PlaceID+"\n"+came.To.Path, func(waiting *[]carried) time.Duration {
		*waiting = append(*waiting, came)
		if len(*waiting) >= mostOnward {
			return 0
		}
		return settleTime
	})
}

func (o *onward) resume() {
	if !o.carrier.Carries() {
		return
	}
	for _, left := range o.ledger.cameBefore() {
		_, err := os.Lstat(filepath.Join(o.ledger.folder.path, left.At))
		if errors.Is(err, fs.ErrNotExist) {
			o.settle(left)
			continue
		}
		o.gather(carried{record: left, file: arrived{name: left.At}})
	}
}

func (l *ledger) cameBefore() []record {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	var left []record
	for _, entry := range l.records {
		if entry.At != "" {
			left = append(left, entry)
		}
	}
	slices.SortFunc(left, func(one, other record) int {
		return cmp.Or(one.SavedAt.Compare(other.SavedAt), strings.Compare(one.Key, other.Key))
	})
	return left
}

func (o *onward) carry(together []carried) {
	came := make([]Came, len(together))
	for index, one := range together {
		came[index] = Came{Path: filepath.Join(o.ledger.folder.path, one.At), As: one.As}
	}
	err := o.carrier.Carry(context.Background(), came, *together[0].To)
	if o.isClosed() && err != nil {
		return
	}
	if err != nil {
		o.logger.Warn("files stay in the folder for received files", "count", len(together), "reason", err)
	}
	for _, one := range together {
		o.settle(one.record)
		if err != nil {
			o.announcer.add(one.file)
		}
	}
}

func (o *onward) settle(done record) {
	o.ledger.forget(done.Key)
	o.ledger.forgetSaved(done.Key)
	o.mutex.Lock()
	defer o.mutex.Unlock()
	delete(o.pending, done.Key)
}

func (o *onward) isClosed() bool {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return o.closed
}

func (o *onward) close() {
	o.mutex.Lock()
	o.closed = true
	o.mutex.Unlock()
	o.gatherer.End()
	o.group.Wait()
}
