package importer

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/files"
	"github.com/xicko/tsynapse/server/internal/importer/tsync"
)

func (w *world) prepared() *run {
	w.t.Helper()
	current, err := w.importer.prepare(w.t.Context())
	if err != nil {
		w.t.Fatal(err)
	}
	w.t.Cleanup(current.close)
	return current
}

func (w *world) linked(content string) (draft string, id uuid.UUID) {
	w.t.Helper()
	current := w.prepared()
	draft, _, err := current.shelf.draft(w.t.Context(), strings.NewReader(content), 1000)
	if err != nil {
		w.t.Fatal(err)
	}
	id = uuid.New()
	if err := current.shelf.link(draft, id); err != nil {
		w.t.Fatal(err)
	}
	return draft, id
}

func (w *world) storeRow(id uuid.UUID, source, content string) {
	w.t.Helper()
	w.execute(`INSERT INTO files (id, device_id, name, size_bytes, received_bytes, sha256, completed_at)
		VALUES ($1, 'x', 'x', length($2::text), length($2::text), sha256($2::text::bytea), now())`, id, content)
	w.execute("INSERT INTO tsync_imports (kind, source_id, target_id, outcome) VALUES ('files', $1, $2::uuid::text, 'imported')", source, id)
}

func (w *world) wantOnlyContent(contents ...string) {
	w.t.Helper()
	entries, err := os.ReadDir(w.filesDir())
	if err != nil {
		w.t.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || strings.HasPrefix(entry.Name(), draftPrefix) {
			w.t.Errorf("%s was left behind", entry.Name())
		}
	}
	if len(entries) != len(contents)+1 {
		w.t.Errorf("%d entries are left, want the marker and %d files", len(entries), len(contents))
	}
	for _, content := range contents {
		if w.count("SELECT count(*) FROM files WHERE completed_at IS NOT NULL AND sha256 = sha256($1::text::bytea)", content) != 1 {
			w.t.Errorf("the hub does not have %q once", content)
		}
	}
}

func (w *world) download(id string) (status int, content string) {
	w.t.Helper()
	response := coretest.Serve(w.t, files.New(w.fixture.Dependencies), coretest.Caller).Get("/files/" + id + "/content")
	return response.Code, response.Body.String()
}

func TestAFileThatIsDeletedDuringTheImportStaysDeleted(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.insert(tsync.Files, w.stored("a.txt", "a"), w.stored("b.txt", "private content"))
	w.insert(tsync.Notifications, notification(w.importer.Now(), "a title", "a text"))
	whole := w.importer.Source
	w.importer.Source = &interrupted{Source: whole, stopAt: tsync.Notifications, stopOnPass: 2, stop: func() {
		api := coretest.Serve(t, files.New(w.fixture.Dependencies), coretest.Caller)
		response := api.Delete("/files/" + w.text("SELECT id::text FROM files WHERE name = 'b.txt'"))
		coretest.WantStatus(t, response.Code, http.StatusNoContent)
	}}
	report := w.run()
	if got := countsOf(report)[kindFiles]; got != (counts{found: 2, imported: 2}) || report.section(kindFiles).Gone != 1 {
		t.Errorf("counted %+v with %d gone", got, report.section(kindFiles).Gone)
	}
	w.wantOnlyContent("a")
	w.importer.Source = whole
	if got := countsOf(w.run())[kindFiles]; got != (counts{found: 2, before: 2}) {
		t.Errorf("the second run counted %+v", got)
	}
	w.wantOnlyContent("a")
}

func TestACleanupBetweenTwoStepsLosesNothing(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	current := w.prepared()
	draft, id := w.linked("content")
	w.sweep()
	w.storeRow(id, "a", "content")
	for range 2 {
		w.sweep()
		if status, content := w.download(id.String()); status != http.StatusOK || content != "content" {
			t.Fatalf("the file is %d %q", status, content)
		}
	}
	if err := current.shelf.place(draft, id); err != nil {
		t.Fatal(err)
	}
	w.sweep()
	if status, content := w.download(id.String()); status != http.StatusOK || content != "content" {
		t.Fatalf("in the end the file is %d %q", status, content)
	}
	w.wantOnlyContent("content")
}

func TestTheContentIsThereBeforeTheHubSeesTheFile(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.insert(tsync.Files, w.stored("a.txt", "content"))
	const gate = 7
	w.execute("CREATE FUNCTION wait_at_the_gate() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM pg_advisory_xact_lock(7); RETURN NEW; END $$")
	w.execute("CREATE TRIGGER gate BEFORE INSERT ON files FOR EACH ROW EXECUTE FUNCTION wait_at_the_gate()")
	holder, err := w.database.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Release()
	if _, err := holder.Exec(t.Context(), "SELECT pg_advisory_lock($1)", gate); err != nil {
		t.Fatal(err)
	}
	ended := make(chan error, 1)
	go func() {
		_, err := w.importer.Run(t.Context())
		ended <- err
	}()
	eventually(t, func() bool {
		return w.count("SELECT count(*) FROM pg_locks WHERE locktype = 'advisory' AND objid = $1 AND NOT granted", gate) == 1
	})
	w.sweep()
	links, err := w.prepared().shelf.links()
	if err != nil || len(links) != 1 {
		t.Errorf("%d links are there before the row, %v, want one", len(links), err)
	}
	for id := range links {
		if content, err := os.ReadFile(filepath.Join(w.filesDir(), id.String())); err != nil || string(content) != "content" {
			t.Errorf("the content before the row is %q, %v", content, err)
		}
	}
	if _, err := holder.Exec(t.Context(), "SELECT pg_advisory_unlock($1)", gate); err != nil {
		t.Fatal(err)
	}
	if err := <-ended; err != nil {
		t.Fatal(err)
	}
	w.wantOnlyContent("content")
}

func TestTheNextRunFinishesWhatACrashLeft(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	for _, name := range []string{"linked", "stored", "deleted"} {
		w.insert(tsync.Files, changed(w.stored(name, name), map[string]any{"_id": name}))
	}
	w.linked("linked")
	_, stored := w.linked("stored")
	w.storeRow(stored, "stored", "stored")
	_, deleted := w.linked("deleted")
	w.storeRow(deleted, "deleted", "deleted")
	api := coretest.Serve(t, files.New(w.fixture.Dependencies), coretest.Caller)
	coretest.WantStatus(t, api.Delete("/files/"+deleted.String()).Code, http.StatusNoContent)

	before := w.snapshot()
	w.dry().run()
	if w.snapshot() != before {
		t.Error("a run without --apply tidied up")
	}
	if got := countsOf(w.run())[kindFiles]; got != (counts{found: 3, imported: 1, before: 2}) {
		t.Errorf("counted %+v", got)
	}
	w.wantOnlyContent("linked", "stored")
	if status, content := w.download(stored.String()); status != http.StatusOK || content != "stored" {
		t.Errorf("the file that was already stored is %d %q", status, content)
	}
}

func TestARowThatTheDatabaseRefusesLeavesNothing(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.insert(tsync.Files, w.stored("a.txt", "content"))
	w.execute(`CREATE FUNCTION refuse() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'no'; END $$`)
	w.execute("CREATE TRIGGER refuse BEFORE INSERT ON files FOR EACH ROW EXECUTE FUNCTION refuse()")
	if _, err := w.importer.Run(t.Context()); err == nil {
		t.Fatal("the import did not notice the refusal")
	}
	w.wantOnlyContent()
	w.execute("DROP TRIGGER refuse ON files")
	w.run()
	w.wantOnlyContent("content")
}

func TestAFileWaitsWhenTheDatabaseGivesNoAnswer(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.insert(tsync.Files, w.stored("a.txt", "content"))
	item := tsync.File{ID: "x", StoredIn: tsync.OnHost, Path: w.stored("a.txt", "content")["path"].(string)}
	gone, err := pgxpool.New(t.Context(), w.database.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	cut := *w
	cut.importer.Database = gone
	current := cut.prepared()
	gone.Close()
	if _, err := current.takeFile(context.Background(), item); err == nil {
		t.Fatal("the file was imported without a database")
	}
	links, err := current.shelf.links()
	if err != nil || len(links) != 1 || w.drafts() != 1 {
		t.Fatalf("%d links and %d drafts wait for the next run, %v, want one", len(links), w.drafts(), err)
	}
	w.run()
	w.wantOnlyContent("content")
}

func TestOnlyAnAnswerOfTheDatabaseDecidesAboutAFile(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	current := w.prepared()
	for name, test := range map[string]struct {
		cause error
		stays bool
	}{
		"a lost connection": {io.ErrUnexpectedEOF, true},
		"no answer in time": {context.DeadlineExceeded, true},
		"a refusal":         {&pgconn.PgError{Code: "23514"}, false},
	} {
		draft, id := w.linked("content")
		if err := current.settleRefused(t.Context(), test.cause); err != nil {
			t.Fatal(err)
		}
		if links, err := current.shelf.links(); err != nil || (links[id] == draft) != test.stays {
			t.Errorf("after %s, the link leads to %q, %v, want it to stay: %t", name, links[id], err, test.stays)
		}
	}
}

func TestLinksOfOthersAreLeftAlone(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.insert(tsync.Files, w.stored("a.txt", "content"))
	own := uuid.NewString()
	for name, target := range map[string]string{own: "elsewhere", "notes": draftPrefix + "x"} {
		if err := os.Symlink(target, filepath.Join(w.filesDir(), name)); err != nil {
			t.Fatal(err)
		}
	}
	w.run()
	for _, name := range []string{own, "notes"} {
		if information, err := os.Lstat(filepath.Join(w.filesDir(), name)); errors.Is(err, fs.ErrNotExist) || information.Mode().Type() != fs.ModeSymlink {
			t.Errorf("the link %s is gone", name)
		}
	}
}
