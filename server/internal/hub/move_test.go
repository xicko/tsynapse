package hub

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/backup"
	"github.com/xicko/tsynapse/server/internal/backuplink"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/nodes"
)

func TestANewServerGoesOnFromTheCopyOnAnotherComputer(t *testing.T) {
	t.Parallel()
	old := newLivingHub(t)
	folder := filepath.Join(t.TempDir(), "backups")
	unlink := old.keepCopies(t, folder)
	coretest.WantStatus(t, old.send(t, owner, http.MethodPut, "/nodes/"+desk.DeviceID+"/trust/"+string(backuplink.Capability), ""), http.StatusNoContent)
	content := movie()
	id := old.keepFile(t, content)
	shot, picture := old.keepPicture(t)
	coretest.WantStatus(t, old.send(t, owner, http.MethodPost, "/notes", `{"body":"remember the milk"}`), http.StatusCreated)
	if _, err := old.pool.Exec(t.Context(), "UPDATE hub_identity SET signing_seed = sha256('a key')"); err != nil {
		t.Fatal(err)
	}
	name := old.save(t)
	copied := old.wantCopy(t, folder, name)
	unlink()
	old.stop()
	if err := os.RemoveAll(old.filesDir); err != nil {
		t.Fatal(err)
	}

	var exported bytes.Buffer
	if _, err := copied.Export(t.Context(), name, &exported, false); err != nil {
		t.Fatal(err)
	}
	pool, filesDir := databasetest.New(t), filepath.Join(t.TempDir(), "files")
	pool.Reset()
	until.True(t, "an unused database", func() bool {
		var connected int
		err := old.pool.QueryRow(t.Context(), "SELECT count(*) FROM pg_stat_activity WHERE datname = $1", pool.Config().ConnConfig.Database).Scan(&connected)
		return err == nil && connected == 0
	})
	place := backup.Place{DatabaseURL: pool.Config().ConnString(), FilesDir: filesDir}
	if _, err := backup.Restore(t.Context(), place, &exported, backup.Options{Replace: true}); err != nil {
		t.Fatal(err)
	}

	var hasKey bool
	if err := pool.QueryRow(t.Context(), "SELECT signing_seed = sha256('a key') FROM hub_identity").Scan(&hasKey); err != nil || !hasKey {
		t.Fatalf("the new server has the key of the hub: %t, %v", hasKey, err)
	}

	moved := startLivingHub(t, pool, filesDir)
	phone := computer{tailnet: moved.tailnet, caller: owner}
	if stored := phone.ask(t, http.MethodGet, "/files/"+id+"/content", "", nil); !bytes.Equal(stored.body, content) {
		t.Fatalf("the file has %d bytes, %d", len(stored.body), stored.status)
	}
	if shown := phone.ask(t, http.MethodGet, "/agent-attachments/"+shot+"/content", "", nil); !bytes.Equal(shown.body, picture) {
		t.Fatalf("the picture has %d bytes, %d", len(shown.body), shown.status)
	}
	if listed := phone.ask(t, http.MethodGet, "/notes", "", nil); !bytes.Contains(listed.body, []byte("remember the milk")) {
		t.Fatalf("the notes are %s", listed.body)
	}
	moved.keepCopies(t, folder)
	linked := coretest.Decode[nodes.NodeList](t, phone.ask(t, http.MethodGet, "/nodes", "", nil).body).Items
	if len(linked) != 1 || !linked[0].Connected || !slices.Equal(linked[0].Capabilities, []string{"backup"}) || len(linked[0].Trust.Given) != 1 {
		t.Fatalf("the computers are %+v", linked)
	}
	first := moved.save(t)
	if first == name {
		t.Fatal("the new server made no backup of its own")
	}
	if isWhole, err := moved.wantCopy(t, folder, first).IsWhole(name); !isWhole || err != nil {
		t.Fatalf("the copy from the old server is whole: %t, %v", isWhole, err)
	}
}
