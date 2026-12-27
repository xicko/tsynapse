package notifications

import (
	"cmp"
	"crypto/sha256"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"

	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	sameEventWithin   = 2 * time.Minute
	otherAppWithin    = 10 * time.Second
	rememberEventFor  = 24 * time.Hour
	mostEvents        = 2000
	rememberSharedFor = 7 * 24 * time.Hour
	learnAgainAfter   = time.Hour
	comparedLetters   = 900
)

var countInTitle = regexp.MustCompile(`\s*\(\d+[^()]*\)`)

type sighting struct {
	deviceID string
	appID    string
	app      string
	id       uuid.UUID
	words    string
	postedAt time.Time
	isLoud   bool
}

type place struct {
	deviceID string
	appID    string
}

type occurrence struct {
	id       uuid.UUID
	words    string
	postedAt time.Time
	notedAt  time.Time
	places   []place
	apps     []string
	isTold   bool
	key      string
}

type sharer struct {
	app      string
	deviceID string
	at       time.Time
}

type noted struct {
	event   *occurrence
	copyOf  uuid.UUID
	rings   bool
	learned []sharer
}

type occurrences struct {
	now func() time.Time

	mutex  sync.Mutex
	recent []*occurrence
	shared map[string]map[string]time.Time
}

func newOccurrences(now func() time.Time) *occurrences {
	return &occurrences{now: now, shared: map[string]map[string]time.Time{}}
}

func (o *occurrences) note(seen sighting) noted {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	event := &occurrence{id: seen.id, words: seen.words, postedAt: seen.postedAt, notedAt: o.now()}
	event.add(seen)
	if seen.words == "" {
		event.isTold = seen.isLoud
		return noted{event: event, rings: seen.isLoud}
	}
	o.forgetOld()
	known := o.closest(seen)
	if known == nil {
		event.isTold = seen.isLoud
		o.recent = append(o.recent, event)
		return noted{event: event, rings: seen.isLoud}
	}
	result := noted{event: known, copyOf: known.id, rings: seen.isLoud && !known.isTold}
	if known.id == uuid.Nil {
		known.id = seen.id
	}
	known.add(seen)
	known.isTold = known.isTold || seen.isLoud
	result.learned = o.learn(known)
	return result
}

func (o *occurrences) recall(seen sighting, original uuid.UUID) noted {
	o.mutex.Lock()
	index := slices.IndexFunc(o.recent, func(event *occurrence) bool { return original != uuid.Nil && event.id == original })
	if index >= 0 {
		defer o.mutex.Unlock()
		o.recent[index].add(seen)
		return noted{event: o.recent[index], copyOf: original}
	}
	o.mutex.Unlock()
	result := o.note(seen)
	o.mutex.Lock()
	defer o.mutex.Unlock()
	if result.event.isTold {
		result.event.key = pushKey(result.event.id)
	}
	return result
}

func (o *occurrences) closest(seen sighting) *occurrence {
	var found *occurrence
	for _, event := range o.recent {
		apart := event.postedAt.Sub(seen.postedAt).Abs()
		if event.words != seen.words || event.isShownBy(seen.deviceID, seen.appID) || apart > o.window(event, seen) {
			continue
		}
		if found == nil || apart < found.postedAt.Sub(seen.postedAt).Abs() {
			found = event
		}
	}
	return found
}

func (o *occurrences) window(event *occurrence, seen sighting) time.Duration {
	isShared := func(app string) bool { return o.isSharing(app, seen.deviceID) }
	if slices.Contains(event.apps, seen.app) || slices.ContainsFunc(event.apps, isShared) {
		return sameEventWithin
	}
	return otherAppWithin
}

func (o *occurrences) learn(event *occurrence) []sharer {
	var learned []sharer
	now := o.now()
	for _, app := range event.apps {
		for _, deviceID := range event.devices() {
			if now.Sub(o.shared[app][deviceID]) < learnAgainAfter {
				continue
			}
			known := sharer{app: app, deviceID: deviceID, at: now}
			o.remember(known)
			learned = append(learned, known)
		}
	}
	return learned
}

func (o *occurrences) remember(known sharer) {
	if o.shared[known.app] == nil {
		o.shared[known.app] = map[string]time.Time{}
	}
	o.shared[known.app][known.deviceID] = known.at
}

func (o *occurrences) isSharing(app, deviceID string) bool {
	last, isKnown := o.shared[app][deviceID]
	return isKnown && o.now().Sub(last) < rememberSharedFor
}

func (o *occurrences) isSharedBeyond(deviceID, app string) bool {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	for other := range o.shared[app] {
		if other != deviceID && o.isSharing(app, other) {
			return true
		}
	}
	return false
}

func (o *occurrences) tell(key string, events []*occurrence) (shownOn, expectedOn []string) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	candidates := map[string]struct{}{}
	for _, event := range events {
		event.key = key
		for _, app := range event.apps {
			for deviceID := range o.shared[app] {
				candidates[deviceID] = struct{}{}
			}
		}
		for _, deviceID := range event.devices() {
			candidates[deviceID] = struct{}{}
		}
	}
	for _, deviceID := range slices.Sorted(maps.Keys(candidates)) {
		isShown := func(event *occurrence) bool { return event.isShownOn(deviceID) }
		isExpected := func(event *occurrence) bool {
			sharesApp := func(app string) bool { return o.isSharing(app, deviceID) }
			return event.isShownOn(deviceID) || slices.ContainsFunc(event.apps, sharesApp)
		}
		switch {
		case all(events, isShown):
			shownOn = append(shownOn, deviceID)
		case all(events, isExpected):
			expectedOn = append(expectedOn, deviceID)
		}
	}
	return shownOn, expectedOn
}

func (o *occurrences) needlessOn(deviceID string, event *occurrence) (key string, isNeedless bool) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	if event.key == "" {
		return "", false
	}
	return event.key, all(o.recent, func(other *occurrence) bool {
		return other.key != event.key || other.isShownOn(deviceID)
	})
}

func (o *occurrences) forgetOld() {
	oldest := o.now().Add(-rememberEventFor)
	o.recent = slices.DeleteFunc(o.recent, func(event *occurrence) bool { return event.notedAt.Before(oldest) })
	if tooMany := len(o.recent) - mostEvents + 1; tooMany > 0 {
		o.recent = slices.Delete(o.recent, 0, tooMany)
	}
}

func (e *occurrence) add(seen sighting) {
	e.places = append(e.places, place{deviceID: seen.deviceID, appID: seen.appID})
	if !slices.Contains(e.apps, seen.app) {
		e.apps = append(e.apps, seen.app)
	}
}

func (e *occurrence) isShownBy(deviceID, appID string) bool {
	return slices.Contains(e.places, place{deviceID: deviceID, appID: appID})
}

func (e *occurrence) isShownOn(deviceID string) bool {
	return slices.ContainsFunc(e.places, func(one place) bool { return one.deviceID == deviceID })
}

func (e *occurrence) devices() []string {
	var found []string
	for _, one := range e.places {
		if !slices.Contains(found, one.deviceID) {
			found = append(found, one.deviceID)
		}
	}
	return found
}

func all[Item any](items []Item, holds func(Item) bool) bool {
	return !slices.ContainsFunc(items, func(item Item) bool { return !holds(item) })
}

func wordsOf(title, body string) string {
	title, body = legible(title), legible(shorten.To(body, comparedLetters))
	title = cmp.Or(strings.TrimSpace(countInTitle.ReplaceAllString(title, "")), title)
	if title == "" && body == "" {
		return ""
	}
	digest := sha256.Sum256([]byte(title + "\x00" + body))
	return string(digest[:])
}

func legible(text string) string {
	visible := strings.Map(func(character rune) rune {
		if unicode.Is(unicode.Cf, character) {
			return -1
		}
		return character
	}, norm.NFKC.String(text))
	return strings.Join(strings.Fields(visible), " ")
}
