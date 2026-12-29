package slowdisk_test

import (
	"context"
	"errors"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/slowdisk"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheAnswerOfTheDiskComesThrough(t *testing.T) {
	t.Parallel()
	refused := errors.New("no such folder")
	answer, err := slowdisk.Ask(t.Context(), func() (int, error) { return 3, refused })
	if answer != 3 || !errors.Is(err, refused) {
		t.Errorf("the answer is %d, %v", answer, err)
	}
}

func TestADiskThatHangsHoldsNobodyUp(t *testing.T) {
	t.Parallel()
	ctx, giveUp := context.WithCancel(t.Context())
	hangs := make(chan struct{})
	defer close(hangs)
	answer, err := slowdisk.Ask(ctx, func() (int, error) {
		giveUp()
		<-hangs
		return 3, nil
	})
	if answer != 0 || !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Errorf("a disk that hangs answers %d, %v", answer, err)
	}
}
