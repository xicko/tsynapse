package notifications

import (
	"slices"
	"sync"
	"time"
)

const (
	sameEventWithin   = 2 * time.Minute
	rememberEventFor  = 24 * time.Hour
	mostEvents        = 2000
	rememberSharedFor = 7 * 24 * time.Hour
)

type occurrence struct {
	content  string
	postedAt time.Time
	notedAt  time.Time
	devices  []string
}

type occurrences struct {
	now func() time.Time

	mutex  sync.Mutex
	recent []*occurrence
	shared map[string]time.Time
}

func newOccurrences(now func() time.Time) *occurrences {
	return &occurrences{now: now, shared: map[string]time.Time{}}
}

func (o *occurrences) note(deviceID, appID string, content NotificationContent) (event *occurrence, isCopy bool) {
	event = &occurrence{postedAt: content.PostedAt, notedAt: o.now(), devices: []string{deviceID}}
	if content.Title == "" && content.Body == "" {
		return event, false
	}
	event.content = string(fingerprint("", appID, content))
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.forgetOld()
	for _, earlier := range o.recent {
		if earlier.isSameAs(event) && !slices.Contains(earlier.devices, deviceID) {
			earlier.devices = append(earlier.devices, deviceID)
			o.shared[appID] = o.now()
			return earlier, true
		}
	}
	o.recent = append(o.recent, event)
	return event, false
}

func (o *occurrences) isOftenOnSeveralDevices(appID string) bool {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	last, found := o.shared[appID]
	return found && o.now().Sub(last) < rememberSharedFor
}

func (o *occurrences) devicesOf(event *occurrence) []string {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return slices.Clone(event.devices)
}

func (o *occurrences) forgetOld() {
	oldest := o.now().Add(-rememberEventFor)
	o.recent = slices.DeleteFunc(o.recent, func(event *occurrence) bool { return event.notedAt.Before(oldest) })
	if tooMany := len(o.recent) - mostEvents + 1; tooMany > 0 {
		o.recent = slices.Delete(o.recent, 0, tooMany)
	}
}

func (o *occurrence) isSameAs(other *occurrence) bool {
	return o.content == other.content && o.postedAt.Sub(other.postedAt).Abs() <= sameEventWithin
}
