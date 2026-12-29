package devices

import (
	"net/http"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func (b *bench) hasFree(free, total float64) {
	b.t.Helper()
	body := map[string]any{"freeBytes": int64(free), "totalBytes": int64(total), "uptimeSeconds": 60}
	coretest.WantStatus(b.t, b.api.Put("/devices/"+laptopID+"/phone-state", body).Code, http.StatusNoContent)
}

func TestTheStorageOfAPhoneIsLowUntilThereIsClearlyMore(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	for _, phone := range []struct {
		when         string
		free, total  float64
		level, keeps int32
	}{
		{"a large phone with enough", 8e9, 256e9, 0, 0},
		{"a large phone a little above the limit", 5e9, 256e9, 0, 1},
		{"a large phone below the limit", 4.9e9, 256e9, 1, 1},
		{"a small phone with the same", 4.9e9, 32e9, 0, 0},
		{"a small phone below its limit", 1.5e9, 32e9, 1, 1},
		{"a phone with nothing left", 0, 32e9, 1, 1},
	} {
		bench.hasFree(phone.free, phone.total)
		if found := bench.look(storageKind)[laptopID]; found.Level != phone.level || found.Keeps != phone.keeps {
			t.Errorf("%s: it finds %+v", phone.when, found)
		}
	}
}

func TestStorageOfLongAgoIsNoNews(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	bench.hasFree(1e9, 128e9)
	bench.clock.advance(storageIsNews + time.Minute)
	if found := bench.look(storageKind)[laptopID]; found.Level != 0 || found.Keeps != 1 {
		t.Errorf("hours later it finds %+v", found)
	}
	bench.clock.advance(storageCountsFor)
	if found, isFound := bench.look(storageKind)[laptopID]; isFound {
		t.Errorf("days later it finds %+v", found)
	}
}
