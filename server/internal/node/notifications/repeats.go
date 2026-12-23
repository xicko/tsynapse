package notifications

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"sync"
	"time"
)

const (
	repeatWindow   = 10 * time.Minute
	mostRemembered = 100
)

type shown struct {
	digest [sha256.Size]byte
	at     time.Time
}

type repeats struct {
	now func() time.Time

	mutex sync.Mutex
	shown []shown
}

func newRepeats(now func() time.Time) *repeats {
	return &repeats{now: now}
}

func (r *repeats) has(post posted) bool {
	digest := sha256.Sum256(fmt.Appendf(nil, "%q", []string{post.appID, post.title, post.body, post.site}))
	now := r.now()
	r.mutex.Lock()
	defer r.mutex.Unlock()
	known := slices.IndexFunc(r.shown, func(earlier shown) bool { return earlier.digest == digest })
	repeated := false
	if known >= 0 {
		repeated = post.replaces && now.Sub(r.shown[known].at).Abs() < repeatWindow
		r.shown = slices.Delete(r.shown, known, known+1)
	}
	r.shown = append(r.shown, shown{digest: digest, at: now})
	if len(r.shown) > mostRemembered {
		r.shown = slices.Delete(r.shown, 0, len(r.shown)-mostRemembered)
	}
	return repeated
}
