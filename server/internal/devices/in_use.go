package devices

import (
	"cmp"
	"context"
	"maps"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	inUseFor        = 150 * time.Second
	afterControlled = time.Minute
)

type ActivityInput struct {
	PathInput
	Body struct {
		InUse      bool `json:"inUse" doc:"Somebody uses the calling device now. Holds for the time in seconds, so say it again before that"`
		Seconds    int  `json:"seconds,omitempty" minimum:"60" maximum:"900" default:"150" doc:"How long it holds without another word"`
		PhonesRing bool `json:"phonesRing,omitempty" doc:"Phones ring as always while the device is in use. A phone says so, and a computer that shows no messages. Without it a message that the device shows reaches the phones without a sound"`
	}
}

type use struct {
	since      time.Time
	until      time.Time
	phonesRing bool
}

type control struct {
	hands int
	until time.Time
}

func (c control) lasts(now time.Time) bool {
	return c.hands > 0 || now.Before(c.until)
}

type uses struct {
	mutex      sync.Mutex
	byDevice   map[string]use
	controlled map[string]control
}

func (u *uses) begin(deviceID string, lasts time.Duration, phonesRing bool, now time.Time) (hasChanged bool) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	if u.controlled[deviceID].lasts(now) {
		return false
	}
	if u.byDevice == nil {
		u.byDevice = map[string]use{}
	}
	last, isKnown := u.byDevice[deviceID]
	goesOn := isKnown && now.Before(last.until)
	if !goesOn {
		last.since = now
	}
	last.until, last.phonesRing = now.Add(lasts), phonesRing
	u.byDevice[deviceID] = last
	return !goesOn
}

func (u *uses) end(deviceID string) (hasChanged bool) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	_, isKnown := u.byDevice[deviceID]
	delete(u.byDevice, deviceID)
	return isKnown
}

func (u *uses) take(deviceID string) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	if u.controlled == nil {
		u.controlled = map[string]control{}
	}
	held := u.controlled[deviceID]
	held.hands++
	u.controlled[deviceID] = held
}

func (u *uses) isControlled(deviceID string, now time.Time) bool {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	return u.controlled[deviceID].lasts(now)
}

func (u *uses) letGo(deviceID string, now time.Time) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	held := u.controlled[deviceID]
	held.hands--
	held.until = now.Add(afterControlled)
	u.controlled[deviceID] = held
}

func (u *uses) since(deviceID string, now time.Time) *time.Time {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	last, isKnown := u.byDevice[deviceID]
	if !isKnown || !now.Before(last.until) {
		return nil
	}
	return &last.since
}

func (u *uses) which(now time.Time, isWanted func(use) bool) []string {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	var found []string
	for deviceID, last := range u.byDevice {
		if now.Before(last.until) && isWanted(last) {
			found = append(found, deviceID)
		}
	}
	return found
}

func (u *uses) forgetSilent(now time.Time) []string {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	var silent []string
	for deviceID, last := range u.byDevice {
		if !now.Before(last.until) {
			delete(u.byDevice, deviceID)
			silent = append(silent, deviceID)
		}
	}
	maps.DeleteFunc(u.controlled, func(_ string, held control) bool { return !held.lasts(now) })
	return silent
}

func (s *Service) putActivity(ctx context.Context, input *ActivityInput) (*core.Empty, error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	var hasChanged bool
	if said := input.Body; said.InUse {
		lasts := cmp.Or(time.Duration(said.Seconds)*time.Second, inUseFor)
		hasChanged = s.uses.begin(input.DeviceID, lasts, said.PhonesRing, s.dependencies.Now())
	} else {
		hasChanged = s.uses.end(input.DeviceID)
	}
	if hasChanged {
		s.publishUpdate(input.DeviceID)
	}
	return nil, nil
}

func (s *Service) PhonesInUse() []string {
	return s.uses.which(s.dependencies.Now(), func(one use) bool { return one.phonesRing })
}

func (s *Service) QuietingPhones() []string {
	return s.uses.which(s.dependencies.Now(), func(one use) bool { return !one.phonesRing })
}

func (s *Service) Control(deviceID string) (letGo func()) {
	s.uses.take(deviceID)
	if s.uses.end(deviceID) {
		s.publishUpdate(deviceID)
	}
	return sync.OnceFunc(func() { s.uses.letGo(deviceID, s.dependencies.Now()) })
}

func (s *Service) IsControlled(deviceID string) bool {
	return s.uses.isControlled(deviceID, s.dependencies.Now())
}

func (s *Service) endSilentUses() {
	for _, deviceID := range s.uses.forgetSilent(s.dependencies.Now()) {
		s.publishUpdate(deviceID)
	}
}
