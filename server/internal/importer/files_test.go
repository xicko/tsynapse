package importer

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/files"
	"github.com/xicko/tsynapse/server/internal/importer/tsync"
)

func changed(document bson.M, changes bson.M) bson.M {
	for field, value := range changes {
		if value == nil {
			delete(document, field)
		} else {
			document[field] = value
		}
	}
	return document
}

func (w *world) filesDir() string {
	return w.fixture.Dependencies.Config.FilesDir
}

func (w *world) drafts() int {
	w.t.Helper()
	found, err := filepath.Glob(filepath.Join(w.filesDir(), draftPrefix+"*"))
	if err != nil {
		w.t.Fatal(err)
	}
	return len(found)
}

func TestImportedFilesCanBeDownloaded(t *testing.T) {
	w := newWorld(t)
	created := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	expires := time.Now().Add(time.Hour).UTC().Truncate(time.Millisecond)
	w.insert(tsync.Files,
		changed(w.stored("Ã¼ber.txt", "content"), bson.M{"createdAt": created, "expiresAt": expires}),
		changed(w.stored("gone device.txt", "other"), bson.M{"tailscaleId": stranger}),
	)
	w.run()
	hub := files.New(w.fixture.Dependencies)
	api := coretest.Serve(t, hub, coretest.Caller)
	listed := coretest.Decode[struct {
		Items []files.File `json:"items"`
	}](t, api.Get("/files").Body.Bytes())
	if len(listed.Items) != 2 || listed.Items[1].Name != "über.txt" {
		t.Fatalf("the hub lists %+v", listed.Items)
	}
	file := listed.Items[1]
	if file.DeviceID != laptopID || !file.CreatedAt.Equal(created) || file.ExpiresAt == nil || !file.ExpiresAt.Equal(expires) || file.MediaType != "text/plain" {
		t.Errorf("the file became %+v", file)
	}
	if listed.Items[0].DeviceID != stranger {
		t.Errorf("the file of a device that is gone belongs to %q", listed.Items[0].DeviceID)
	}
	w.sweep()
	content := api.Get("/files/" + file.ID + "/content")
	if content.Code != http.StatusOK || content.Body.String() != "content" {
		t.Fatalf("the content is %d %q", content.Code, content.Body)
	}
	information, err := os.Stat(filepath.Join(w.filesDir(), file.ID))
	if err != nil || information.Mode().Perm() != contentMode {
		t.Errorf("the content has the mode %v, %v", information.Mode(), err)
	}
}

func TestFilesThatCannotBeImported(t *testing.T) {
	w := newWorld(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(w.storage), "outside.txt"), []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "outside.txt"), filepath.Join(w.storage, "link")); err != nil {
		t.Fatal(err)
	}
	truncated := w.stored("cut.txt", "the whole content")
	if err := os.WriteFile(filepath.Join(w.storage, truncated["path"].(string)), []byte("the who"), 0o600); err != nil {
		t.Fatal(err)
	}
	for id, document := range map[string]bson.M{
		"changed":     truncated,
		"gone":        changed(w.stored("a", "a"), bson.M{"path": "gone.txt"}),
		"parent":      changed(w.stored("b", "b"), bson.M{"path": "../outside.txt"}),
		"deeper":      changed(w.stored("c", "c"), bson.M{"path": "x/../../outside.txt"}),
		"linked":      changed(w.stored("d", "d"), bson.M{"path": "link"}),
		"folder":      changed(w.stored("e", "e"), bson.M{"path": "."}),
		"pathless":    changed(w.stored("f", "f"), bson.M{"path": nil}),
		"odd path":    changed(w.stored("g", "g"), bson.M{"path": bson.A{"a"}}),
		"expired":     changed(w.stored("h", "h"), bson.M{"expiresAt": time.Now().Add(-time.Minute)}),
		"on supabase": {"storedIn": "supabase", "path": "x"},
		"nowhere":     {"storedIn": nil, "path": "x"},
	} {
		document["_id"] = id
		w.insert(tsync.Files, document)
	}
	for _, world := range []*world{w.dry(), w} {
		report := world.run()
		if got := countsOf(report)[kindFiles]; got != (counts{found: 11, skipped: 11}) {
			t.Errorf("counted %+v", got)
		}
		for id, reason := range map[string]string{
			"changed": "checksum", "gone": "is gone", "parent": "outside the storage folder", "deeper": "outside the storage folder",
			"linked": "not a file", "folder": "not a file", "pathless": "not a file", "odd path": "not a file", "expired": "expired",
			"on supabase": "TSYN_IMPORT_SUPABASE_URL", "nowhere": "does not say where",
		} {
			world.wantSkipped(report, kindFiles, id, reason)
		}
	}
	if w.count("SELECT count(*) FROM files") != 0 || w.drafts() != 0 {
		t.Error("something of a skipped file stayed")
	}
	restored := []byte("the whole content")
	if err := os.WriteFile(filepath.Join(w.storage, truncated["path"].(string)), restored, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := countsOf(w.run())[kindFiles]; got != (counts{found: 11, imported: 1, skipped: 10}) {
		t.Errorf("after the file came back, counted %+v", got)
	}
}

func TestUntidyFiles(t *testing.T) {
	w := newWorld(t)
	long := strings.Repeat("é", 300) + ".tar.gz"
	for id, document := range map[string]bson.M{
		"path name":   changed(w.stored("../../etc/pass\\wd\x00\n", "1"), bson.M{}),
		"long name":   w.stored(long, "2"),
		"no name":     changed(w.stored("x", "3"), bson.M{"name": 5, "mimetype": "not a type", "tailscaleId": nil}),
		"dots":        w.stored("..", "4"),
		"no checksum": changed(w.stored("y", "5"), bson.M{"sha256": nil, "sizeBytes": "many", "createdAt": "2026-01-02 03:04:05"}),
		"future":      changed(w.stored("z", "6"), bson.M{"createdAt": time.Now().Add(1000 * time.Hour)}),
		"empty":       w.stored("empty", ""),
	} {
		document["_id"] = id
		w.insert(tsync.Files, document)
	}
	report := w.run()
	if got := countsOf(report)[kindFiles]; got != (counts{found: 7, imported: 7}) {
		t.Fatalf("counted %+v, %+v", got, report.section(kindFiles).Skipped)
	}
	w.wantNote(report, kindFiles, "no checksum", "no checksum")
	target := "(SELECT target_id FROM tsync_imports WHERE source_id = $1)"
	for id, want := range map[string]string{
		"path name": ".._.._etc_pass_wd", "long name": strings.Repeat("é", 251) + "….gz", "no name": defaultFileName, "dots": defaultFileName,
	} {
		if got := w.text("SELECT name FROM files WHERE id::text = "+target, id); got != want {
			t.Errorf("%s: the name is %q, want %q", id, got, want)
		}
	}
	for query, id := range map[string]string{
		"SELECT count(*) FROM files WHERE media_type = 'application/octet-stream' AND device_id = 'unknown' AND id::text = " + target: "no name",
		"SELECT count(*) FROM files WHERE created_at = '2026-01-02T03:04:05Z' AND octet_length(sha256) = 32 AND id::text = " + target: "no checksum",
		"SELECT count(*) FROM files WHERE created_at <= now() AND id::text = " + target:                                               "future",
		"SELECT count(*) FROM files WHERE size_bytes = 0 AND completed_at IS NOT NULL AND id::text = " + target:                       "empty",
	} {
		if w.count(query, id) != 1 {
			t.Errorf("%s was not imported as expected", id)
		}
	}
}

type slowStore struct {
	tsync.Store
	onRead func(count int)
}

func (s slowStore) Open(ctx context.Context, file tsync.File) (io.ReadCloser, error) {
	content, err := s.Store.Open(ctx, file)
	if err != nil {
		return nil, err
	}
	return &slowContent{ReadCloser: content, onRead: s.onRead}, nil
}

type slowContent struct {
	io.ReadCloser
	count  int
	onRead func(count int)
}

func (s *slowContent) Read(buffer []byte) (int, error) {
	s.count++
	s.onRead(s.count)
	return s.ReadCloser.Read(buffer[:min(len(buffer), 1000)])
}

func TestAStopInTheMiddleOfAFile(t *testing.T) {
	w := newWorld(t)
	w.insert(tsync.Files, w.stored("large.bin", strings.Repeat("0123456789", 1000)))
	ctx, cancel := context.WithCancel(t.Context())
	stopping := w.importer
	stopping.Contents.Host = slowStore{Store: w.importer.Contents.Host, onRead: func(count int) {
		if count == 3 {
			if w.drafts() != 1 {
				t.Error("the content does not go to a draft first")
			}
			cancel()
		}
	}}
	if _, err := stopping.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() = %v, want a cancellation", err)
	}
	if w.count("SELECT count(*) FROM files") != 0 || w.count("SELECT count(*) FROM tsync_imports") != 0 || w.drafts() != 0 {
		t.Fatal("half a file stayed")
	}
	if err := os.WriteFile(filepath.Join(w.filesDir(), draftPrefix+"left-by-a-crash"), []byte("half"), 0o600); err != nil {
		t.Fatal(err)
	}
	w.run()
	if w.count("SELECT count(*) FROM files WHERE completed_at IS NOT NULL AND size_bytes = 10000") != 1 || w.drafts() != 0 {
		t.Fatal("the next run did not finish the work")
	}
}

type failing struct {
	tsync.Store
}

func (f failing) Open(ctx context.Context, file tsync.File) (io.ReadCloser, error) {
	content, err := f.Store.Open(ctx, file)
	if err != nil {
		return nil, err
	}
	return struct {
		io.Reader
		io.Closer
	}{io.MultiReader(io.LimitReader(content, 2), broken{}), content}, nil
}

type broken struct{}

func (broken) Read([]byte) (int, error) {
	return 0, fs.ErrPermission
}

func TestAFileThatBreaksOffIsSkipped(t *testing.T) {
	w := newWorld(t)
	w.insert(tsync.Files, changed(w.stored("a.txt", "content"), bson.M{"_id": "a"}))
	whole := w.importer.Contents.Host
	w.importer.Contents.Host = failing{Store: whole}
	report := w.run()
	w.wantSkipped(report, kindFiles, "a", "stopped in the middle")
	if w.drafts() != 0 {
		t.Error("half a file stayed")
	}
	w.importer.Contents.Host = whole
	if got := countsOf(w.run())[kindFiles]; got != (counts{found: 1, imported: 1}) {
		t.Errorf("the second run counted %+v", got)
	}
}

func TestTheHubCleansUpWhileFilesArrive(t *testing.T) {
	w := newWorld(t)
	const count = 60
	for index := range count {
		w.insert(tsync.Files, w.stored(strings.Repeat("n", index+1), strings.Repeat("c", index)))
	}
	ctx, stop := context.WithCancel(t.Context())
	sweeping := make(chan int, 1)
	go func() {
		sweeps := 0
		for ctx.Err() == nil {
			short, cancel := context.WithTimeout(ctx, 5*time.Millisecond)
			if err := files.New(w.fixture.Dependencies).Run(short); err != nil && ctx.Err() == nil {
				t.Error(err)
			}
			cancel()
			sweeps++
		}
		sweeping <- sweeps
	}()
	report := w.run()
	stop()
	if <-sweeping == 0 {
		t.Fatal("the hub never cleaned up")
	}
	w.sweep()
	if got := countsOf(report)[kindFiles]; got != (counts{found: count, imported: count}) {
		t.Errorf("counted %+v", got)
	}
	if kept := w.count("SELECT count(*) FROM files WHERE completed_at IS NOT NULL"); kept != count {
		t.Errorf("%d files are left, want %d", kept, count)
	}
}

func TestARowThatTheHubDropsIsTriedAgain(t *testing.T) {
	w := newWorld(t)
	w.execute(`CREATE FUNCTION sweep_once() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF NEW.completed_at IS NOT NULL AND (SELECT last_value FROM sweeps) < 3 THEN
				PERFORM nextval('sweeps');
				RETURN NULL;
			END IF;
			RETURN NEW;
		END $$`)
	w.execute("CREATE SEQUENCE sweeps")
	w.execute("CREATE TRIGGER sweep BEFORE UPDATE ON files FOR EACH ROW EXECUTE FUNCTION sweep_once()")
	w.insert(tsync.Files, w.stored("a.txt", "content"))
	if got := countsOf(w.run())[kindFiles]; got != (counts{found: 1, imported: 1}) {
		t.Errorf("counted %+v", got)
	}
	w.execute("DELETE FROM files WHERE completed_at IS NULL")
	w.sweep()
	if entries, err := os.ReadDir(w.filesDir()); err != nil || len(entries) != 2 {
		t.Errorf("%d entries are left, %v, want the marker and one file", len(entries), err)
	}
}

func TestAFileThatTheHubDropsLateIsCopiedAgain(t *testing.T) {
	w := newWorld(t)
	w.insert(tsync.Files, w.stored("a.txt", "a"), w.stored("b.txt", "b"), changed(w.stored("short.txt", "c"), bson.M{"_id": "short", "expiresAt": time.Now().Add(time.Hour)}))
	w.insert(tsync.Notifications, notification(time.Now(), "a title", "a text"))
	now := time.Now()
	w.importer.Now = func() time.Time { return now }
	w.importer.Source = &interrupted{Source: w.importer.Source, stopAt: tsync.Notifications, stopOnPass: 2, stop: func() {
		w.execute("DELETE FROM files WHERE name <> 'a.txt'")
		now = now.Add(2 * time.Hour)
	}}
	report := w.run()
	if got := countsOf(report)[kindFiles]; got != (counts{found: 3, imported: 2, skipped: 1}) {
		t.Errorf("counted %+v", got)
	}
	w.wantSkipped(report, kindFiles, "short", "expired")
	w.sweep()
	if w.count("SELECT count(*) FROM files WHERE completed_at IS NOT NULL AND name IN ('a.txt', 'b.txt')") != 2 {
		t.Error("the dropped file did not come back")
	}
	if w.count("SELECT count(*) FROM tsync_imports WHERE kind = 'files'") != 2 {
		t.Error("the records do not match the files")
	}
}

func TestAFileThatArrivedIsNotTakenBack(t *testing.T) {
	w := newWorld(t)
	w.insert(tsync.Files, w.stored("a.txt", "content"))
	w.run()
	current, err := w.importer.prepare(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer current.close()
	finished, unfinished := uuid.MustParse(w.text("SELECT id::text FROM files")), uuid.New()
	w.execute("INSERT INTO files (id, device_id, name, size_bytes) VALUES ($1, 'x', 'x', 1)", unfinished)
	if err := os.WriteFile(filepath.Join(w.filesDir(), unfinished.String()), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for id, stays := range map[uuid.UUID]bool{finished: true, unfinished: false} {
		if err := current.withdraw(t.Context(), id); err != nil {
			t.Fatal(err)
		}
		_, err := os.Stat(filepath.Join(w.filesDir(), id.String()))
		if (err == nil) != stays || (w.count("SELECT count(*) FROM files WHERE id = $1", id) == 1) != stays {
			t.Errorf("after taking it back, the content is there: %v, want %t", err, stays)
		}
	}
}

func TestFilesOnSupabase(t *testing.T) {
	const key = "key-for-the-test"
	asked := 0
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		asked++
		if request.Method != http.MethodGet || request.Header.Get("apikey") != key {
			t.Errorf("Supabase received %s", request.Method)
		}
		if strings.HasSuffix(request.URL.Path, "/tsync-storage/small.txt") {
			_, _ = io.WriteString(response, "small")
			return
		}
		http.NotFound(response, request)
	}))
	defer server.Close()
	w := newWorld(t)
	bucket, err := tsync.NewBucket(server.URL, key)
	if err != nil {
		t.Fatal(err)
	}
	w.importer.Contents.Supabase = bucket
	digest := sha256.Sum256([]byte("small"))
	w.insert(tsync.Files,
		bson.M{"_id": "small", "storedIn": "supabase", "path": "small.txt", "name": "small.txt", "sizeBytes": 5, "sha256": checksumText(digest[:])},
		bson.M{"_id": "wrong", "storedIn": "supabase", "path": "small.txt", "name": "other.txt", "sha256": strings.Repeat("00", 32)},
		bson.M{"_id": "gone", "storedIn": "supabase", "path": "gone.txt", "name": "gone.txt"},
	)
	planned := w.dry().run()
	if got := countsOf(planned)[kindFiles]; got != (counts{found: 3, imported: 3}) || asked != 0 {
		t.Errorf("planned %+v with %d requests", got, asked)
	}
	w.wantNote(planned, kindFiles, "small", "checked with --apply")
	report := w.run()
	if got := countsOf(report)[kindFiles]; got != (counts{found: 3, imported: 1, skipped: 2}) {
		t.Errorf("counted %+v", got)
	}
	w.wantSkipped(report, kindFiles, "wrong", "checksum")
	w.wantSkipped(report, kindFiles, "gone", "is gone")
}

func TestAFullDiskIsNotFilled(t *testing.T) {
	name := filepath.Join(t.TempDir(), "content")
	if err := os.WriteFile(name, []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}
	for limit, want := range map[int64]error{5: nil, 4: errTooLarge, 0: errTooLarge, -1 << 40: errTooLarge} {
		source, err := os.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := readAll(t.Context(), io.Discard, source, limit); !errors.Is(err, want) {
			t.Errorf("readAll() with room for %d = %v, want %v", limit, err, want)
		}
		if err := source.Close(); err != nil {
			t.Error(err)
		}
	}
}

func checksumText(digest []byte) string {
	const digits = "0123456789ABCDEF"
	text := &strings.Builder{}
	for _, part := range digest {
		text.WriteByte(digits[part>>4])
		text.WriteByte(digits[part&0xf])
	}
	return text.String()
}
