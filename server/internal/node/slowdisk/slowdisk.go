package slowdisk

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func Ask[Answer any](ctx context.Context, ask func() (Answer, error)) (Answer, error) {
	type given struct {
		answer Answer
		err    error
	}
	answers := make(chan given, 1)
	go func() {
		answer, err := ask()
		answers <- given{answer: answer, err: err}
	}()
	select {
	case first := <-answers:
		return first.answer, first.err
	case <-ctx.Done():
		var none Answer
		return none, nodelink.Errorf(nodelink.CodeUnavailable, "the disk of this computer answers too slowly")
	}
}
