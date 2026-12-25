package push

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"
)

type outcome struct {
	at           time.Time
	workedAt     time.Time
	failingSince time.Time
	failures     int
	refused      bool
	atSignIn     bool
	unknown      bool
}

type outcomes struct {
	mutex sync.Mutex
	ways  map[string]outcome
}

func (o *outcomes) of(provider string) outcome {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return o.ways[provider]
}

func (o *outcomes) note(provider string, err error, now time.Time) {
	said, meaning := saidAboutTheWay(err)
	if meaning == saysNothing {
		return
	}
	o.mutex.Lock()
	defer o.mutex.Unlock()
	if o.ways == nil {
		o.ways = map[string]outcome{}
	}
	known := o.ways[provider]
	known.at = now
	if meaning == saysItWorks {
		o.ways[provider] = outcome{at: now, workedAt: now}
		return
	}
	if known.failures == 0 {
		known.failingSince = now
	}
	known.failures++
	known.refused = meaning == saysItIsRefused
	known.atSignIn = said.provider == providerGoogle
	o.ways[provider] = known
}

func (o *outcomes) noteBark(deviceID string, err error, now time.Time) {
	way := barkOn(deviceID)
	o.note(way, err, now)
	if !isUnknownToBark(err) {
		return
	}
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.ways[way] = outcome{at: now, unknown: true}
}

func (o *outcomes) forget(way string) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	delete(o.ways, way)
}

type meaning int

const (
	saysNothing meaning = iota
	saysItWorks
	saysItFails
	saysItIsRefused
)

func saidAboutTheWay(err error) (failure, meaning) {
	if err == nil {
		return failure{}, saysItWorks
	}
	var failed *failure
	if !errors.As(err, &failed) || failed.provider == providerStore || errors.Is(failed.cause, context.Canceled) {
		return failure{}, saysNothing
	}
	switch {
	case failed.code == fcmUnregistered, failed.code == barkUnknown:
		return *failed, saysItWorks
	case failed.code == fcmOtherProject:
		return *failed, saysNothing
	case failed.status == http.StatusUnauthorized, failed.status == http.StatusForbidden:
		return *failed, saysItIsRefused
	case failed.provider == providerGoogle && failed.status == http.StatusBadRequest:
		return *failed, saysItIsRefused
	case failed.status == 0, failed.status == http.StatusTooManyRequests, failed.status >= http.StatusInternalServerError:
		return *failed, saysItFails
	}
	return *failed, saysNothing
}
