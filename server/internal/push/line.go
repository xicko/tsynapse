package push

import (
	"slices"
	"time"
)

type line struct {
	first    []message
	yielding []message
}

func (l *line) add(added message) (pushedOut []message, accepted bool) {
	if l.replace(added) {
		return nil, true
	}
	if !added.GivesWay {
		if len(l.first) >= queueSize {
			return nil, false
		}
		l.first = append(l.first, added)
		return nil, true
	}
	if len(l.yielding) >= yieldingSize {
		pushedOut = append(pushedOut, l.yielding[0])
		l.yielding = l.yielding[1:]
	}
	l.yielding = append(l.yielding, added)
	return pushedOut, true
}

func (l *line) replace(added message) bool {
	part, index := l.find(added.Key)
	if index < 0 {
		return false
	}
	if (*part)[index].GivesWay == added.GivesWay {
		(*part)[index] = added
		return true
	}
	*part = slices.Delete(*part, index, index+1)
	return false
}

func (l *line) remove(keys []string) {
	isUnwanted := func(waiting message) bool { return slices.Contains(keys, waiting.Key) }
	l.first = slices.DeleteFunc(l.first, isUnwanted)
	l.yielding = slices.DeleteFunc(l.yielding, isUnwanted)
}

func (l *line) with(key string) []message {
	part, index := l.find(key)
	if index < 0 {
		return nil
	}
	return []message{(*part)[index]}
}

func (l *line) putBack(tried message, behind bool) (isNewest bool) {
	if _, index := l.find(tried.Key); index >= 0 {
		return false
	}
	part := &l.first
	if tried.GivesWay {
		part = &l.yielding
	}
	if behind {
		*part = append(*part, tried)
		return true
	}
	*part = slices.Insert(*part, 0, tried)
	return true
}

func (l *line) take(now time.Time) (next message, expired []message, found bool) {
	for _, part := range []*[]message{&l.first, &l.yielding} {
		for len(*part) > 0 {
			next, *part = (*part)[0], (*part)[1:]
			if now.Before(next.ExpiresAt) {
				return next, expired, true
			}
			expired = append(expired, next)
		}
	}
	return message{}, expired, false
}

func (l *line) find(key string) (part *[]message, index int) {
	for _, part := range []*[]message{&l.first, &l.yielding} {
		if index := slices.IndexFunc(*part, func(waiting message) bool { return waiting.Key == key }); index >= 0 {
			return part, index
		}
	}
	return nil, -1
}
