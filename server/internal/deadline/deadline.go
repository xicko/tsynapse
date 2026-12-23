package deadline

import (
	"context"
	"time"
)

var Past = time.Unix(1, 0)

func WhenDone(ctx context.Context, act func()) func() bool {
	finished := make(chan struct{})
	release := context.AfterFunc(ctx, func() {
		defer close(finished)
		act()
	})
	return func() bool {
		if release() {
			return true
		}
		<-finished
		return false
	}
}
