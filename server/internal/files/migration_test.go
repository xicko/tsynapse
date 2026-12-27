package files

import (
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/database"
)

func (h *harness) migrationParts(name string) (up, down string) {
	h.t.Helper()
	migrations, err := database.Migrations()
	if err != nil {
		h.t.Fatal(err)
	}
	content, err := fs.ReadFile(migrations, name)
	if err != nil {
		h.t.Fatal(err)
	}
	up, down, found := strings.Cut(string(content), "-- +goose Down")
	if !found {
		h.t.Fatalf("%s has no way back", name)
	}
	return up, down
}

func (h *harness) executeAll(statements string) {
	h.t.Helper()
	connection, err := h.fixture.Dependencies.Database.Acquire(h.t.Context())
	if err != nil {
		h.t.Fatal(err)
	}
	defer connection.Release()
	if _, err := connection.Conn().PgConn().Exec(h.t.Context(), statements).ReadAll(); err != nil {
		h.t.Fatal(err)
	}
}

func TestFilesThatWaitDuringTheUpdateGetTheLongerTime(t *testing.T) {
	t.Parallel()
	h := newHarnessWithNamedComputer(t)
	start := h.clock.Now()
	waiting := h.leaveFor("waiting", map[string]any{"keepSeconds": threeDays})
	delivered := h.leaveFor("delivered", map[string]any{"keepSeconds": threeDays})
	h.delivered(computer, delivered.ID, "")
	fixed := h.leaveFor("fixed", map[string]any{"expiresAt": start.Add(time.Hour)})
	always := h.leaveFor("always", nil)
	h.execute("UPDATE files SET expires_at = $1 WHERE id = $2", start.Add(3*day), waiting.ID)

	up, down := h.migrationParts("20261223000011_files_undelivered.sql")
	h.executeAll(down)
	h.executeAll(up)

	h.wantExpiry(waiting.ID, start.Add(undeliveredLifetime))
	h.wantExpiry(delivered.ID, start.Add(3*day))
	h.wantExpiry(fixed.ID, start.Add(time.Hour))
	if expiry := h.file(always.ID).ExpiresAt; expiry != nil {
		t.Fatalf("a file without a limit expires at %s", expiry)
	}
}

func TestAGroupOnItsWayDuringTheUpdateKnowsItsFiles(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	trip := membership("trip-0001", "Trip", 3, "")
	first := h.sendWithKeyIn(trip, "a", []byte("a"))
	h.storeIn(trip, "without a key", []byte("b"))

	up, down := h.migrationParts("20261227000036_files_of_a_group.sql")
	h.executeAll(down)
	h.executeAll(up)

	h.wantToldAtTheEnd(trip, first, []byte("a"))
}
