package clipboard

import (
	"bytes"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	mostClips = 200
	mostBytes = 4 << 20

	mostPictures     = 5
	mostPictureBytes = 20 << 20
)

type clip struct {
	id         uuid.UUID
	deviceID   string
	deviceName string
	text       string
	picture    *copiedPicture
	key        string
	sensitive  bool
	copiedAt   time.Time
	movedAt    time.Time
	expiresAt  time.Time
	taken      taking
}

type taking struct {
	deviceID string
	at       time.Time
}

type emptied struct {
	all, pictures int
}

type shelf struct {
	mutex   sync.Mutex
	clips   map[string][]clip
	emptied emptied
}

func newShelf() *shelf {
	return &shelf{clips: map[string][]clip{}}
}

func (s *shelf) put(owner string, added clip, echo time.Duration, emptied emptied) (kept clip, isNew bool, err error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	switch {
	case s.emptied.all != emptied.all:
		return clip{}, false, errOff
	case added.picture != nil && s.emptied.pictures != emptied.pictures:
		return clip{}, false, errPicturesOff
	}
	clips := alive(s.clips[owner], added.copiedAt)
	s.clips[owner] = clips
	if repeated := slices.IndexFunc(clips, added.isRepeated); repeated >= 0 {
		return clips[repeated], false, nil
	}
	if newest := len(clips) - 1; newest >= 0 && added.isEchoOf(clips[newest], echo) {
		return clips[newest], false, nil
	}
	if back := slices.IndexFunc(clips, func(one clip) bool { return added.comesBackFrom(one, echo) }); back >= 0 {
		clips[back].taken = taking{}
		return clips[back], false, nil
	}
	added.movedAt = added.copiedAt
	clips = slices.DeleteFunc(clips, added.holdsSameAs)
	s.clips[owner] = withinLimits(append(clips, added))
	return added, true, nil
}

func (c clip) isRepeated(earlier clip) bool {
	return c.key != "" && c.key == earlier.key && c.deviceID == earlier.deviceID
}

func (c clip) isEchoOf(earlier clip, within time.Duration) bool {
	keepsSecret := earlier.sensitive || !c.sensitive
	return keepsSecret && c.holdsSameAs(earlier) && c.copiedAt.Sub(earlier.movedAt) < within
}

func (c clip) comesBackFrom(earlier clip, within time.Duration) bool {
	return c.picture != nil && earlier.picture != nil && c.deviceID == earlier.taken.deviceID &&
		c.copiedAt.Sub(earlier.taken.at) < within && c.picture.isAsLargeAs(earlier.picture.ClipPicture)
}

func (p ClipPicture) isAsLargeAs(other ClipPicture) bool {
	isTurned := p.Width == other.Height && p.Height == other.Width
	return isTurned || p.Width == other.Width && p.Height == other.Height
}

func (c clip) holdsSameAs(other clip) bool {
	if c.picture == nil || other.picture == nil {
		return c.picture == other.picture && c.text == other.text
	}
	return c.picture.sum == other.picture.sum
}

func (c clip) size() int {
	if c.picture == nil {
		return len(c.text)
	}
	return len(c.picture.content)
}

type room struct {
	clips, bytes int
}

func (r *room) takes(size int) bool {
	if r.clips == 0 || size > r.bytes {
		r.clips = 0
		return false
	}
	r.clips--
	r.bytes -= size
	return true
}

func withinLimits(clips []clip) []clip {
	forTexts, forPictures := room{clips: mostClips, bytes: mostBytes}, room{clips: mostPictures, bytes: mostPictureBytes}
	kept := make([]clip, 0, len(clips))
	for _, one := range slices.Backward(clips) {
		left := &forTexts
		if one.picture != nil {
			left = &forPictures
		}
		if left.takes(one.size()) {
			kept = append(kept, one)
		}
	}
	slices.Reverse(kept)
	return kept
}

func alive(clips []clip, now time.Time) []clip {
	return slices.DeleteFunc(clips, func(one clip) bool { return !one.expiresAt.After(now) })
}

func (s *shelf) fetchNewest(owner string, withPictures bool, now time.Time) (clip, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	clips := alive(s.clips[owner], now)
	s.clips[owner] = clips
	for place, one := range slices.Backward(clips) {
		if one.isFor(withPictures) {
			clips[place].movedAt = now
			return clips[place], true
		}
	}
	return clip{}, false
}

func (c clip) isFor(withPictures bool) bool {
	return withPictures || c.picture == nil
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

func (s *shelf) noteTaken(owner identity.Caller, id uuid.UUID, now time.Time) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	clips := s.clips[owner.Login]
	if place := slices.IndexFunc(clips, func(one clip) bool { return one.id == id }); place >= 0 {
		clips[place].taken = taking{deviceID: owner.DeviceID, at: now}
	}
}

func (s *shelf) before(owner string, id uuid.UUID, search string, withPictures bool, count int, now time.Time) []clip {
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
		if bytes.Compare(one.id[:], id[:]) < 0 && one.isFor(withPictures) && one.matches(search) {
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

func (s *shelf) timesEmptied() emptied {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.emptied
}

func (s *shelf) emptyAll() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.emptied.all++
	hadSome := len(s.clips) > 0
	clear(s.clips)
	return hadSome
}

func (s *shelf) forgetPictures() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.emptied.pictures++
	return s.drop(func(one clip) bool { return one.picture != nil })
}

func (s *shelf) expire(now time.Time) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.drop(func(one clip) bool { return !one.expiresAt.After(now) })
}

func (s *shelf) drop(isOver func(clip) bool) (gone bool) {
	for owner, clips := range s.clips {
		before := len(clips)
		clips = slices.DeleteFunc(clips, isOver)
		gone = gone || len(clips) < before
		s.clips[owner] = clips
		if len(clips) == 0 {
			delete(s.clips, owner)
		}
	}
	return gone
}
