package files

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/diskspace"
)

func TestAnUploadGetsTheRoomOfOldBackups(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	free := int64(reservedBytes)
	h.service.measure = func(string) (diskspace.Space, error) {
		return diskspace.Space{Free: free, Total: reservedBytes * 2}, nil
	}
	backups := &coretest.Backups{Spare: 500}
	h.service.dependencies.Backups = backups
	if available := h.available(); available != 500 {
		t.Fatalf("available = %d, want what the old backups hold", available)
	}
	h.want(h.propose(map[string]any{"name": "a", "sizeBytes": 400}), http.StatusInsufficientStorage)
	if want := []int64{reservedBytes + 400}; !slices.Equal(backups.Released, want) {
		t.Fatalf("asked for %v, want %v", backups.Released, want)
	}
	backups.WhenReleased = func() { free += 500 }
	h.create(map[string]any{"name": "a", "sizeBytes": 400})
}
