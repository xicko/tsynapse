package importer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.mongodb.org/mongo-driver/v2/bson"
	"tailscale.com/ipn/ipnstate"
	"tailscale.com/types/key"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/files"
	"github.com/xicko/tsynapse/server/internal/importer/tsync"
	"github.com/xicko/tsynapse/server/internal/importer/tsync/tsynctest"
	"github.com/xicko/tsynapse/server/internal/jobs/cron"
)

const (
	laptop, laptopID = "1001", "nLaptopCNTRL"
	phone, phoneID   = "1002", "nPhoneCNTRL"
	stranger         = "9999"
	retention        = 30 * 24 * time.Hour
)

type oldSide interface {
	Insert(collection string, documents ...any)
	Address(user string) string
}

type world struct {
	t        *testing.T
	old      oldSide
	storage  string
	database *pgxpool.Pool
	fixture  *coretest.Fixture
	importer Importer
}

func newWorld(t *testing.T) *world {
	t.Helper()
	return newWorldWith(t, tsynctest.New(t), "")
}

func newWorldWith(t *testing.T, old oldSide, user string) *world {
	t.Helper()
	pool := databasetest.New(t)
	w := &world{t: t, old: old, storage: t.TempDir(), database: pool, fixture: coretest.New(pool)}
	w.fixture.Tailnet.Value = &ipnstate.Status{
		Self: &ipnstate.PeerStatus{NodeID: 1001, ID: laptopID},
		Peer: map[key.NodePublic]*ipnstate.PeerStatus{key.NewNode().Public(): {NodeID: 1002, ID: phoneID}},
	}
	for _, id := range []string{laptopID, phoneID} {
		w.execute("INSERT INTO devices (id, name, hostname, os, addresses, online) VALUES ($1, $1, $1, 'linux', '{}', true)", id)
	}
	filesDir := filepath.Join(t.TempDir(), "files")
	w.fixture.Dependencies.Config = config.Hub{FilesDir: filesDir, NotificationRetention: retention}
	w.sweep()
	source, err := tsync.Open(old.Address(user), "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := source.Close(context.Background()); err != nil {
			t.Error(err)
		}
	})
	w.importer = Importer{
		Source:   source,
		Contents: tsync.Stores{Host: tsync.Folder{Path: w.storage}},
		Database: pool,
		Tailnet:  w.fixture.Tailnet,
		Now:      time.Now,
		Options: Options{
			Apply: true, Zone: time.UTC, FilesDir: filesDir, Retention: retention,
			CheckSchedule: func(schedule string) error {
				_, err := cron.Parse(schedule)
				return err
			},
		},
	}
	return w
}

func (w *world) sweep() {
	w.t.Helper()
	ctx, cancel := context.WithCancel(w.t.Context())
	stopped := make(chan error, 1)
	hub := files.New(w.fixture.Dependencies)
	go func() { stopped <- hub.Run(ctx) }()
	eventually(w.t, func() bool {
		_, err := os.Stat(filepath.Join(w.fixture.Dependencies.Config.FilesDir, markerName))
		return err == nil
	})
	time.Sleep(20 * time.Millisecond)
	cancel()
	if err := <-stopped; err != nil {
		w.t.Fatal(err)
	}
}

func eventually(t *testing.T, isDone func() bool) {
	t.Helper()
	for range 500 {
		if isDone() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("it did not happen in time")
}

func (w *world) execute(statement string, arguments ...any) {
	w.t.Helper()
	if _, err := w.database.Exec(w.t.Context(), statement, arguments...); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) count(query string, arguments ...any) int {
	w.t.Helper()
	count := 0
	if err := w.database.QueryRow(w.t.Context(), query, arguments...).Scan(&count); err != nil {
		w.t.Fatal(err)
	}
	return count
}

func (w *world) text(query string, arguments ...any) string {
	w.t.Helper()
	text := ""
	if err := w.database.QueryRow(w.t.Context(), query, arguments...).Scan(&text); err != nil {
		w.t.Fatal(err)
	}
	return text
}

func (w *world) insert(collection tsync.Collection, documents ...bson.M) {
	w.t.Helper()
	for _, document := range documents {
		if _, found := document["_id"]; !found {
			document["_id"] = bson.NewObjectID()
		}
		w.old.Insert(string(collection), document)
	}
}

func (w *world) stored(name, content string) bson.M {
	w.t.Helper()
	digest := sha256.Sum256([]byte(name))
	path := hex.EncodeToString(digest[:]) + ".bin"
	if err := os.WriteFile(filepath.Join(w.storage, path), []byte(content), 0o600); err != nil {
		w.t.Fatal(err)
	}
	digest = sha256.Sum256([]byte(content))
	return bson.M{
		"storedIn": "host", "tailscaleId": laptop, "name": name, "path": path, "sizeBytes": len(content),
		"mimetype": "text/plain", "sha256": hex.EncodeToString(digest[:]), "createdAt": time.Now().Add(-48 * time.Hour),
	}
}

func notification(at time.Time, title, text string) bson.M {
	return bson.M{
		"type": "android", "tailscaleId": phone, "timestamp": at.UnixMilli(), "createdAt": at,
		"android": bson.M{"packageName": "org.example.chat", "timestamp": at.UnixMilli(), "title": title, "text": text},
	}
}

func (w *world) fill() {
	w.t.Helper()
	w.insert(tsync.Settings, bson.M{
		"_id":   settingsID,
		"alert": bson.M{"enabled": false, "denylist": bson.A{phone, stranger}},
		"wol":   bson.M{"enabled": true, "port": 2500},
	})
	w.insert(tsync.DeviceConfigs,
		bson.M{"_id": laptop, "batterySync": false, "windowsConfig": bson.M{"macAddress": "00-00-5E-00-53-01"}},
		bson.M{"_id": phone, "batterySync": true, "androidConfig": bson.M{"adb": bson.M{"port": 5555}}},
		bson.M{"_id": stranger, "batterySync": false},
	)
	w.insert(tsync.BlockRules,
		bson.M{"type": "text", "text": "Low Battery"},
		bson.M{"type": "text", "text": "low battery", "tailscaleId": nil},
		bson.M{"type": "packageIdentifier", "packageIdentifier": "org.example.noise", "tailscaleId": phone},
		bson.M{"type": "text", "text": "secret", "tailscaleId": stranger},
	)
	w.insert(tsync.Jobs,
		bson.M{"name": "Drink", "type": "REMINDER", "cronExpression": "0 0 9 * * *", "isActive": true, "data": bson.M{"message": "Water"}},
		bson.M{"name": "Garden", "type": "COUNT", "cronExpression": "0 8 * * 1", "isActive": false, "data": bson.M{"startDate": "2026/01/05", "message": "days"}},
		bson.M{"name": "Site", "type": "HEALTHCHECK", "cronExpression": "*/5 * * * *", "isActive": true, "data": bson.M{"url": "https://site.example/health"}},
		bson.M{"name": "handleServiceHealthCheckCron", "type": "HEALTHCHECK", "cronExpression": "*/5 * * * *", "isActive": true, "data": bson.M{}},
	)
	w.insert(tsync.Files, w.stored("one.txt", "one"), w.stored("two.txt", "two two"),
		bson.M{"storedIn": "supabase", "tailscaleId": laptop, "name": "small.txt", "path": "small.txt"})
	now := time.Now()
	w.insert(tsync.Notifications,
		notification(now.Add(-time.Hour), "first title", "first text"),
		notification(now.Add(-2*time.Hour), "second title", "second text"),
		notification(now.Add(-60*24*time.Hour), "old title", "old text"),
	)
}

func (w *world) run() Report {
	w.t.Helper()
	report, err := w.importer.Run(w.t.Context())
	if err != nil {
		w.t.Fatal(err)
	}
	return report
}

func (w *world) dry() *world {
	dry := *w
	dry.importer.Options.Apply = false
	return &dry
}

type counts struct {
	found, imported, before, present, skipped int
}

func countsOf(report Report) map[string]counts {
	all := map[string]counts{}
	for _, section := range report.Sections {
		all[section.Kind] = counts{section.Found, section.Imported, section.Before, section.Present, section.SkippedCount()}
	}
	return all
}

func (w *world) section(report Report, kind string) *Section {
	w.t.Helper()
	index := slices.IndexFunc(report.Sections, func(section *Section) bool { return section.Kind == kind })
	if index < 0 {
		w.t.Fatalf("the report has no %s", kind)
	}
	return report.Sections[index]
}

func (w *world) wantSkipped(report Report, kind, id, reason string) {
	w.t.Helper()
	w.wantFinding(w.section(report, kind).Skipped, id, reason)
}

func (w *world) wantNote(report Report, kind, id, note string) {
	w.t.Helper()
	w.wantFinding(w.section(report, kind).Notes, id, note)
}

func (w *world) wantFinding(findings []Finding, id, text string) {
	w.t.Helper()
	if !slices.ContainsFunc(findings, func(finding Finding) bool {
		return strings.Contains(finding.Text, text) && slices.Contains(finding.IDs, id)
	}) {
		w.t.Errorf("%q is not named for %s in %+v", text, id, findings)
	}
}

func (w *world) snapshot() string {
	w.t.Helper()
	snapshot := &strings.Builder{}
	for _, table := range []string{
		"settings", "device_configs", "notification_rules", "jobs", "files", "notifications", "recent_notifications", "tsync_imports",
	} {
		rows := w.text(fmt.Sprintf("SELECT coalesce(string_agg(row_to_json(%[1]s)::text, E'\\n' ORDER BY row_to_json(%[1]s)::text), '') FROM %[1]s", table))
		fmt.Fprintf(snapshot, "%s\n%s\n", table, rows)
	}
	entries, err := os.ReadDir(w.fixture.Dependencies.Config.FilesDir)
	if err != nil {
		w.t.Fatal(err)
	}
	for _, entry := range entries {
		content, err := os.ReadFile(filepath.Join(w.fixture.Dependencies.Config.FilesDir, entry.Name()))
		if err != nil {
			w.t.Fatal(err)
		}
		fmt.Fprintf(snapshot, "%s %x\n", entry.Name(), sha256.Sum256(content))
	}
	return snapshot.String()
}
