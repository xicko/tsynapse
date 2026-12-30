package slowdisk

import (
	"context"
	"path/filepath"
	"strings"
	"sync"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	MostAtOnce = 8

	partsOfPlace = 3
)

var errSlow = nodelink.Errorf(nodelink.CodeUnavailable, "the disk of this computer answers too slowly")

var waiting = struct {
	sync.Mutex

	at map[string]int
}{at: map[string]int{}}

func enter(place string) bool {
	waiting.Lock()
	defer waiting.Unlock()
	if waiting.at[place] >= MostAtOnce {
		return false
	}
	waiting.at[place]++
	return true
}

func leave(place string) {
	waiting.Lock()
	defer waiting.Unlock()
	if waiting.at[place]--; waiting.at[place] == 0 {
		delete(waiting.at, place)
	}
}

func PlaceOf(path string) string {
	path = filepath.Clean(path)
	if drive := filepath.VolumeName(path); drive != "" {
		return drive
	}
	separator := string(filepath.Separator)
	parts := strings.SplitN(path, separator, partsOfPlace+1)
	return strings.Join(parts[:min(len(parts), partsOfPlace)], separator)
}

func Ask[Answer any](ctx context.Context, place string, ask func() (Answer, error)) (Answer, error) {
	if !enter(place) {
		var none Answer
		return none, errSlow
	}
	return answered(ctx, func() { leave(place) }, ask)
}

func answered[Answer any](ctx context.Context, leave func(), ask func() (Answer, error)) (Answer, error) {
	type given struct {
		answer Answer
		err    error
	}
	answers := make(chan given, 1)
	go func() {
		defer leave()
		answer, err := ask()
		answers <- given{answer: answer, err: err}
	}()
	select {
	case first := <-answers:
		return first.answer, first.err
	case <-ctx.Done():
		var none Answer
		return none, errSlow
	}
}
