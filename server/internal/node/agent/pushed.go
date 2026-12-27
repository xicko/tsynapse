package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
)

const (
	pushedName  = "pushed.json"
	mostPushed  = 300
	arrivingEnd = ".new"
)

type pushedWork struct {
	Branch  string    `json:"branch"`
	LeftOut int64     `json:"leftOut,omitempty"`
	At      time.Time `json:"at"`
}

func (e *Executor) pushedBefore() map[string]pushedWork {
	if e.state == nil {
		return nil
	}
	content, err := e.state.ReadFile(pushedName)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	var pushed map[string]pushedWork
	if err == nil {
		err = json.Unmarshal(content, &pushed)
	}
	if err != nil {
		e.logger.Warn("what was pushed before is not known", "error", withoutPath(err))
		return nil
	}
	return pushed
}

func (e *Executor) rememberPush(parcel git.Parcel) {
	e.pushing.Lock()
	defer e.pushing.Unlock()
	pushed := e.pushedBefore()
	if pushed == nil {
		pushed = map[string]pushedWork{}
	}
	pushed[parcel.Mark] = pushedWork{Branch: parcel.Branch, LeftOut: int64(len(parcel.Omitted)), At: time.Now().UTC()}
	newest := slices.SortedFunc(maps.Keys(pushed), func(one, other string) int { return pushed[other].At.Compare(pushed[one].At) })
	for _, mark := range newest[min(len(newest), mostPushed):] {
		delete(pushed, mark)
	}
	if err := e.savePushed(pushed); err != nil {
		e.logger.Warn("a push is forgotten", "error", withoutPath(err))
	}
}

func (e *Executor) savePushed(pushed map[string]pushedWork) error {
	if e.state == nil {
		return nil
	}
	content, err := json.Marshal(pushed)
	if err != nil {
		return fmt.Errorf("note what was pushed: %w", err)
	}
	if err := e.state.WriteFile(pushedName+arrivingEnd, content, 0o600); err != nil {
		return err
	}
	return e.state.Rename(pushedName+arrivingEnd, pushedName)
}
