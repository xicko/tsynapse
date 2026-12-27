package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/install"
	"github.com/xicko/tsynapse/server/internal/node/running"
)

func TestTheCodeOfAHeavyCommandIsGivenBack(t *testing.T) {
	t.Parallel()
	if code, isSaid := exitCode(fmt.Errorf("run: %w", running.EndedError{Code: 7})); code != 7 || !isSaid {
		t.Errorf("a command that ended with 7 gives %d, %t", code, isSaid)
	}
	if code, isSaid := exitCode(fmt.Errorf("install: %w", install.ErrAtWork)); code != 75 || isSaid {
		t.Fatalf("an installation that could end work exits with %d", code)
	}
	if code, isSaid := exitCode(errors.New("no")); code != 1 || isSaid {
		t.Errorf("another problem gives %d, %t", code, isSaid)
	}
}

func TestOnlyASettingOfTheNodeGivesMorePlaces(t *testing.T) {
	t.Setenv("TSYN_NODE_HEAVY_PLACES", "9")
	settings := filepath.Join(t.TempDir(), installedName)
	if places, err := heavyPlaces(settings); places != 1 || err != nil {
		t.Errorf("without settings there are %d places, %v", places, err)
	}
	for content, wanted := range map[string]int{"": 1, "TSYN_NODE_HEAVY_PLACES=2\n": 2, "TSYN_NODE_HEAVY_PLACES=two\n": 1} {
		if err := os.WriteFile(settings, []byte("TSYN_HUB_URL=http://hub\n"+content), 0o600); err != nil {
			t.Fatal(err)
		}
		if places, err := heavyPlaces(settings); places != wanted || (err != nil) != (content == "TSYN_NODE_HEAVY_PLACES=two\n") {
			t.Errorf("%q gives %d places, %v", content, places, err)
		}
	}
}
