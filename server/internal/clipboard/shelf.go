package clipboard

import (
	"bytes"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	mostClips = 200
	mostBytes = 4 << 20
)

type clip struct {
	id         uuid.UUID
	deviceID   string
	deviceName string
	text       string
	key        string
	sensitive  bool
	copiedAt   time.Time
	movedAt    time.Time
	expiresAt  time.Time
}

type shelf struct {
	mutex   sync.Mutex
	clips   map[string][]clip
	emptied int
}

func newShelf() *shelf {
	return &shelf{clips: map[string][]clip{}}
}

func (s *shelf) put(owner string, added clip, echo time.Duration, emptied int) (kept clip, isNew bool, err error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.emptied != emptied {
		return clip{}, false, errOff
	}
	clips := alive(s.clips[owner], added.copiedAt)
	s.clips[owner] = clips
	if repeated := slices.IndexFunc(clips, added.isRepeated); repeated >= 0 {
		return clips[repeated], false, nil
	}
	if newest := len(clips) - 1; newest >= 0 && added.isEchoOf(clips[newest], echo) {
		return clips[newest], false, nil
	}
	added.movedAt = added.copiedAt
	clips = slices.DeleteFunc(clips, func(one clip) bool { return one.text == added.text })
	s.clips[owner] = withinLimits(append(clips, added))
	return added, true, nil
}

func (c clip) isRepeated(earlier clip) bool {
	return c.key != "" && c.key == earlier.key && c.deviceID == earlier.deviceID
}

func (c clip) isEchoOf(earlier clip, within time.Duration) bool {
	keepsSecret := earlier.sensitive || !c.sensitive
	return keepsSecret && c.text == earlier.text && c.copiedAt.Sub(earlier.movedAt) < within
}

func withinLimits(clips []clip) []clip {
	size, first := 0, len(clips)
	for first > 0 && len(clips)-first < mostClips && size+len(clips[first-1].text) <= mostBytes {
		first--
		size += len(clips[first].text)
	}
	return slices.Clone(clips[first:])
}

func alive(clips []clip, now time.Time) []clip {
	return slices.DeleteFunc(clips, func(one clip) bool { return !one.expiresAt.After(now) })
}

func (s *shelf) fetchNewest(owner string, now time.Time) (clip, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	clips := alive(s.clips[owner], now)
	s.clips[owner] = clips
	if len(clips) == 0 {
		return clip{}, false
	}
	newest := &clips[len(clips)-1]
	newest.movedAt = now
	return *newest, true
}

func (s *shelf) find(owner string, id uuid.UUID, now time.Time) (clip, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	clips := alive(s.clips[owner], now)
	s.clips[owner] = clips
	place := slices.IndexFunc(clips, func(one clip) bool { return one.id == id })
	if place < 0 {
		return clip{}, false
	}
	return clips[place], true
}

func (s *shelf) before(owner string, id uuid.UUID, search string, count int, now time.Time) []clip {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	clips := alive(s.clips[owner], now)
	s.clips[owner] = clips
	search = strings.ToLower(search)
	found := []clip{}
	for _, one := range slices.Backward(clips) {
		if len(found) == count {
			break
		}
		if bytes.Compare(one.id[:], id[:]) < 0 && one.matches(search) {
			found = append(found, one)
		}
	}
	return found
}

func (c clip) matches(search string) bool {
	return search == "" || !c.sensitive && strings.Contains(strings.ToLower(c.text), search)
}

func (s *shelf) remove(owner string, id uuid.UUID) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	before := len(s.clips[owner])
	s.clips[owner] = slices.DeleteFunc(s.clips[owner], func(one clip) bool { return one.id == id })
	return len(s.clips[owner]) < before
}

func (s *shelf) empty(owner string) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	hadSome := len(s.clips[owner]) > 0
	delete(s.clips, owner)
	return hadSome
}

func (s *shelf) timesEmptied() int {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.emptied
}

func (s *shelf) emptyAll() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.emptied++
	hadSome := len(s.clips) > 0
	clear(s.clips)
	return hadSome
}

func (s *shelf) expire(now time.Time) (gone bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for owner, clips := range s.clips {
		before := len(clips)
		clips = alive(clips, now)
		gone = gone || len(clips) < before
		s.clips[owner] = clips
		if len(clips) == 0 {
			delete(s.clips, owner)
		}
	}
	return gone
}
