package importer

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/xicko/tsynapse/server/internal/importer/tsync"
	"github.com/xicko/tsynapse/server/internal/importer/tsync/tsynctest"
)

var filled = map[string]counts{
	kindSettings:      {found: 1, imported: 1},
	kindDevices:       {found: 3, imported: 2, skipped: 1},
	kindMuted:         {found: 2, imported: 1, skipped: 1},
	kindRules:         {found: 4, imported: 2, present: 1, skipped: 1},
	kindJobs:          {found: 4, imported: 3, skipped: 1},
	kindFiles:         {found: 3, imported: 2, skipped: 1},
	kindNotifications: {found: 3, imported: 2, skipped: 1},
}

func (w *world) wantRows() {
	w.t.Helper()
	for query, want := range map[string]int{
		"SELECT count(*) FROM settings WHERE NOT alerts_enabled AND wake_enabled":                                   1,
		"SELECT count(*) FROM device_configs":                                                                       2,
		"SELECT count(*) FROM device_configs WHERE NOT battery_sync_enabled AND mac_address = '00:00:5e:00:53:01'":  1,
		"SELECT count(*) FROM device_configs WHERE battery_sync_enabled AND NOT alerts_enabled AND adb_port = 5555": 1,
		"SELECT count(*) FROM notification_rules":                                                                   2,
		"SELECT count(*) FROM jobs WHERE NOT enabled AND time_zone = 'UTC'":                                         3,
		"SELECT count(*) FROM jobs":                                                                                 3,
		"SELECT count(*) FROM files WHERE completed_at IS NOT NULL AND received_bytes = size_bytes":                 2,
		"SELECT count(*) FROM files":                                                                                2,
		"SELECT count(*) FROM notifications JOIN notification_sources AS source ON source.id = notifications.source_id WHERE device_id = 'nPhoneCNTRL' AND platform = 'android'": 2,
		"SELECT count(*) FROM notifications": 2,
		"SELECT count(*) FROM notifications WHERE posted_at > now() - interval '3 hours' AND created_at = posted_at": 2,
		"SELECT count(*) FROM tsync_imports": 14,
	} {
		if got := w.count(query); got != want {
			w.t.Errorf("%s = %d, want %d", query, got, want)
		}
	}
}

func TestTheCountsMatchOnBothSides(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.fill()
	report := w.run()
	if got := countsOf(report); !maps.Equal(got, filled) {
		t.Fatalf("counted %v, want %v", got, filled)
	}
	for kind, count := range countsOf(report) {
		if count.found != count.imported+count.before+count.present+count.skipped {
			t.Errorf("%s: %+v does not add up", kind, count)
		}
	}
	if !report.Finished || !report.Applied {
		t.Errorf("the report says finished %t, applied %t", report.Finished, report.Applied)
	}
	w.wantRows()
}

func TestASecondRunChangesNothing(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.fill()
	w.run()
	before := w.snapshot()
	report := w.run()
	for kind, want := range filled {
		want.before, want.imported, want.present = want.imported+want.present, 0, 0
		if got := countsOf(report)[kind]; got != want {
			t.Errorf("%s: counted %+v, want %+v", kind, got, want)
		}
	}
	if after := w.snapshot(); after != before {
		t.Fatalf("the second run changed something:\n%s\nwas\n%s", after, before)
	}
}

func TestWithoutTheFlagNothingChanges(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.fill()
	before := w.snapshot()
	report := w.dry().run()
	if got := countsOf(report); !maps.Equal(got, filled) || report.Applied {
		t.Fatalf("counted %v, want %v", got, filled)
	}
	if after := w.snapshot(); after != before {
		t.Fatalf("a run without --apply changed something:\n%s\nwas\n%s", after, before)
	}
}

func TestTheOldSideOnlySeesReads(t *testing.T) {
	t.Parallel()
	server := tsynctest.New(t)
	w := newWorldWith(t, server, "")
	w.fill()
	w.run()
	allowed := []string{"hello", "isMaster", "ismaster", "find", "getMore", "killCursors", "endSessions"}
	for _, command := range server.Commands() {
		if !slices.Contains(allowed, command) {
			t.Errorf("tsync received the command %s", command)
		}
	}
}

func TestWhatChangedInTsynapseStays(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.fill()
	w.run()
	for _, statement := range []string{
		"UPDATE settings SET alerts_enabled = true, wake_enabled = false",
		"UPDATE device_configs SET battery_sync_enabled = true, mac_address = NULL, alerts_enabled = true, adb_port = 4444",
		"DELETE FROM notification_rules WHERE kind = 'app'",
		"UPDATE jobs SET name = 'Drink more', enabled = true, schedule = '0 10 * * *' WHERE name = 'Drink'",
		"DELETE FROM jobs WHERE name = 'Site'",
		"DELETE FROM notifications WHERE title = 'first title'",
		"DELETE FROM files WHERE name = 'one.txt'",
	} {
		w.execute(statement)
	}
	w.sweep()
	before := w.snapshot()
	report := w.run()
	if after := w.snapshot(); after != before {
		t.Fatalf("the import undid a change:\n%s\nwas\n%s", after, before)
	}
	for _, kind := range []string{kindRules, kindJobs, kindFiles, kindNotifications} {
		if gone := report.section(kind).Gone; gone != 1 {
			t.Errorf("%s: %d imported items are gone, want 1", kind, gone)
		}
	}
}

func TestWhatWasSetInTsynapseBeforeStays(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.execute("INSERT INTO device_configs (device_id, mac_address, adb_port) VALUES ($1, '02:00:00:00:00:01', 4444)", laptopID)
	w.execute("INSERT INTO notification_rules (kind, pattern) VALUES ('text', 'LOW battery')")
	w.execute(`INSERT INTO jobs (name, kind, schedule, parameters)
		VALUES ('Drink', 'reminder', '0 9 * * *', '{"message": "Water"}'), ('Garden', 'day_count', '0 8 * * 1', '{"since": "2026-01-06"}')`)
	w.fill()
	want := maps.Clone(filled)
	want[kindRules] = counts{found: 4, imported: 1, present: 2, skipped: 1}
	want[kindJobs] = counts{found: 4, imported: 2, present: 1, skipped: 1}
	if got := countsOf(w.dry().run()); !maps.Equal(got, want) {
		t.Errorf("planned %v, want %v", got, want)
	}
	if got := countsOf(w.run()); !maps.Equal(got, want) {
		t.Errorf("counted %v, want %v", got, want)
	}
	if got := w.count("SELECT count(*) FROM device_configs WHERE mac_address = '02:00:00:00:00:01' AND adb_port = 4444 AND NOT battery_sync_enabled"); got != 1 {
		t.Error("the import replaced a device setting of tsynapse")
	}
	if got := w.count("SELECT count(*) FROM jobs WHERE name = 'Garden (tsync)' AND kind = 'day_count' AND NOT enabled"); got != 1 {
		t.Error("the second job of the same name is missing")
	}
}

type interrupted struct {
	Source
	stopAt     tsync.Collection
	stopOnPass int
	after      int
	stop       func()
}

func (i *interrupted) Each(ctx context.Context, collection tsync.Collection, visit func(tsync.Document) error, fields ...string) error {
	if collection == i.stopAt {
		i.stopOnPass--
	}
	seen := 0
	return i.Source.Each(ctx, collection, func(item tsync.Document) error {
		if seen++; collection == i.stopAt && i.stopOnPass == 0 && seen > i.after {
			i.stop()
		}
		return visit(item)
	}, fields...)
}

func TestAStoppedImportGoesOn(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.fill()
	now := time.Now()
	const more = 3 * notificationBatch
	for index := range more {
		w.insert(tsync.Notifications, notification(now.Add(-time.Duration(index)*time.Second), "a title", "a text"))
	}
	ctx, cancel := context.WithCancel(t.Context())
	stopping := w.importer
	stopping.Source = &interrupted{Source: w.importer.Source, stopAt: tsync.Notifications, stopOnPass: 2, after: notificationBatch + 10, stop: cancel}
	report, err := stopping.Run(ctx)
	if !errors.Is(err, context.Canceled) || report.Finished {
		t.Fatalf("Run() = %v, finished %t, want a cancellation", err, report.Finished)
	}
	stored := w.count("SELECT count(*) FROM notifications")
	if counted := report.section(kindNotifications).Imported; stored == 0 || stored >= more || counted != stored {
		t.Fatalf("%d notifications were stored and %d counted before the stop", stored, counted)
	}
	second := countsOf(w.run())[kindNotifications]
	if want := (counts{found: more + 3, imported: more + 2 - stored, before: stored, skipped: 1}); second != want {
		t.Fatalf("the second run counted %+v, want %+v", second, want)
	}
	if got := w.count("SELECT count(*) FROM notifications"); got != more+2 {
		t.Fatalf("%d notifications in the end, want %d", got, more+2)
	}
}

func TestTwoImportsAtOnce(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.fill()
	results := make(chan error, 6)
	var running sync.WaitGroup
	for range cap(results) {
		running.Go(func() {
			_, err := w.importer.Run(t.Context())
			results <- err
		})
	}
	running.Wait()
	close(results)
	succeeded := 0
	for err := range results {
		if err == nil {
			succeeded++
		} else if !errors.Is(err, errBusy) {
			t.Errorf("Run() = %v, want success or %v", err, errBusy)
		}
	}
	if succeeded == 0 {
		t.Fatal("no import succeeded")
	}
	w.wantRows()
}

func TestAnImportNeedsTheRightSurroundings(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		prepare func(w *world)
		want    error
		both    bool
	}{
		"a database without this version": {func(w *world) { w.execute("DROP TABLE tsync_imports") }, errNotReady, true},
		"a hub that never saw a device":   {func(w *world) { w.execute("DELETE FROM devices") }, errNotReady, true},
		"the files of another hub":        {func(w *world) { w.execute("UPDATE file_store SET id = gen_random_uuid()") }, errForeignFolder, true},
		"only unknown devices":            {func(w *world) { w.fixture.Tailnet.Value.Self, w.fixture.Tailnet.Value.Peer = nil, nil }, errNoDevice, false},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.fill()
			test.prepare(w)
			if _, err := w.importer.Run(t.Context()); !errors.Is(err, test.want) {
				t.Errorf("Run() = %v, want %v", err, test.want)
			}
			_, err := w.dry().importer.Run(t.Context())
			if errors.Is(err, test.want) != test.both {
				t.Errorf("a run without --apply gave %v", err)
			}
			if got := w.count("SELECT count(*) FROM jobs"); got != 0 {
				t.Errorf("%d jobs were imported anyway", got)
			}
		})
	}
}

func TestAnEmptyOldSideIsAProblem(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	for _, world := range []*world{w, w.dry()} {
		if _, err := world.importer.Run(t.Context()); !errors.Is(err, errEmpty) {
			t.Errorf("Run() = %v, want %v", err, errEmpty)
		}
	}
}

func TestADeviceCanBeNamed(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.insert(tsync.DeviceConfigs, bson.M{"_id": stranger, "batterySync": false}, bson.M{"_id": "555", "batterySync": false})
	w.importer.Options.Devices = map[string]string{stranger: "nNobodyCNTRL"}
	if _, err := w.importer.Run(t.Context()); err == nil || !strings.Contains(err.Error(), "nNobodyCNTRL") {
		t.Fatalf("Run() = %v, want an error about the unknown device", err)
	}
	w.importer.Options.Devices = map[string]string{stranger: laptopID}
	report := w.run()
	if got := countsOf(report)[kindDevices]; got != (counts{found: 2, imported: 1, skipped: 1}) {
		t.Fatalf("counted %+v", got)
	}
	if w.count("SELECT count(*) FROM device_configs WHERE device_id = $1 AND NOT battery_sync_enabled", laptopID) != 1 {
		t.Fatal("the named device got no settings")
	}
	if remarks := strings.Join(report.Remarks, "\n"); !strings.Contains(remarks, "Of the 2 devices that tsync names, 1 were found") || !strings.Contains(remarks, "old id: 555.") {
		t.Fatalf("the remarks do not name the missing device: %s", remarks)
	}
}

func TestTheReportShowsNoPrivateText(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.fill()
	for _, world := range []*world{w.dry(), w, w} {
		output := &strings.Builder{}
		if err := world.run().Write(output); err != nil {
			t.Fatal(err)
		}
		for _, private := range []string{"title", "text", "Water", "Drink", "Low", "secret", "one.txt", "site.example"} {
			if strings.Contains(output.String(), private) {
				t.Errorf("the report shows %q:\n%s", private, output)
			}
		}
		for _, wanted := range []string{"notifications", "switched off", "clone rule", "TSYN_APP_ALIASES", "TSYN_IMPORT_SUPABASE_URL", "time-zone"} {
			if !strings.Contains(output.String(), wanted) {
				t.Errorf("the report does not name %q:\n%s", wanted, output)
			}
		}
	}
}
