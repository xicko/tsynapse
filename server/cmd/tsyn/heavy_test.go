package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/running"
)

func TestTheCodeOfAHeavyCommandIsGivenBack(t *testing.T) {
	t.Parallel()
	if code, isSaid := exitCode(fmt.Errorf("run: %w", running.Ended{Code: 7})); code != 7 || !isSaid {
		t.Errorf("a command that ended with 7 gives %d, %t", code, isSaid)
	}
	if code, isSaid := exitCode(errors.New("no")); code != 1 || isSaid {
		t.Errorf("another problem gives %d, %t", code, isSaid)
	}
}
