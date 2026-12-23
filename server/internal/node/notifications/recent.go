package notifications

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"slices"
	"sync"
	"time"
)

const (
	repeatWindow   = 10 * time.Minute
	mostRemembered = 100
)

var (
	number     = regexp.MustCompile(`\d[\d.,:]*`)
	percentage = regexp.MustCompile(`\d\s?%`)
)

type digest [sha256.Size]byte

type shown struct {
	app           digest
	id            digest
	text          digest
	withoutNumber digest
	progress      bool
	at            time.Time
}

type recent struct {
	now func() time.Time

	mutex sync.Mutex
	shown []shown
}

func newRecent(now func() time.Time) *recent {
	return &recent{now: now}
}

func (r *recent) saysNothingNew(post posted) bool {
	current := shown{
		app:           digestOf(post.appID),
		text:          digestOf(post.title, post.body, post.site),
		withoutNumber: digestOf(number.ReplaceAllString(post.title, ""), number.ReplaceAllString(post.body, ""), post.site),
		at:            r.now(),
	}
	if post.id != "" {
		current.id = digestOf(post.appID, post.id)
	}
	r.mutex.Lock()
	defer r.mutex.Unlock()
	nothingNew := false
	if index := r.whatItReplaces(current, post.replaces); index >= 0 {
		earlier := r.shown[index]
		if current.at.Sub(earlier.at).Abs() < repeatWindow {
			current.progress = percentage.MatchString(post.title+"\n"+post.body) &&
				(earlier.progress || earlier.withoutNumber == current.withoutNumber)
			nothingNew = current.progress || earlier.text == current.text
		}
		r.shown = slices.Delete(r.shown, index, index+1)
	}
	r.shown = append(r.shown, current)
	if len(r.shown) > mostRemembered {
		r.shown = slices.Delete(r.shown, 0, len(r.shown)-mostRemembered)
	}
	return nothingNew
}

func (r *recent) whatItReplaces(current shown, replaces bool) int {
	hasID := current.id != digest{}
	if hasID {
		if index := slices.IndexFunc(r.shown, func(earlier shown) bool { return earlier.id == current.id }); index >= 0 {
			return index
		}
	}
	if !replaces {
		return -1
	}
	for index, earlier := range slices.Backward(r.shown) {
		if earlier.app == current.app {
			if hasID && earlier.id != (digest{}) {
				return -1
			}
			return index
		}
	}
	return -1
}

func digestOf(parts ...string) digest {
	return sha256.Sum256(fmt.Appendf(nil, "%q", parts))
}
