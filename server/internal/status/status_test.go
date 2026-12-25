package status

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/diskspace"
)

type fakeSources struct {
	computers []core.LinkedComputer
	reports   map[string]time.Time
	ways      []core.PushWay
	backup    time.Time

	backupBytes int64
	failure     error
}

func (k fakeSources) LinkedComputers(context.Context) ([]core.LinkedComputer, error) {
	return k.computers, nil
}

func (k fakeSources) LastReports(context.Context) (map[string]time.Time, error) {
	return k.reports, nil
}
func (k fakeSources) Ways(context.Context) []core.PushWay           { return k.ways }
func (k fakeSources) LastBackup(context.Context) (time.Time, error) { return k.backup, nil }
func (k fakeSources) StoredBytes(context.Context) (int64, error)    { return k.backupBytes, k.failure }

const wanted = `tsynapse hub test
running since 2026-05-01 08:00 UTC, 3 d 4 h
disk: 12.5 GB free of 40.0 GB
database: 23.0 MB, 1 of 10 connections in use
  notifications 12.0 MB
what takes the room:
  files 1.5 GB
  notifications 12.0 MB
last backup: 2026-05-04 04:00 UTC
push over Firebase: works
push over ntfy: refuses the key of the hub
computers:
  desk 1.2.0, linked
  book 1.1.0, not linked
devices, with their last request, battery and notifications:
  phone 1.2.0: 2026-05-04 11:59 UTC | 2026-05-04 11:45 UTC | -
`

func TestTheTextHasEverythingInOrder(t *testing.T) {
	t.Parallel()
	at := func(day, hour, minute int) time.Time { return time.Date(2026, 5, day, hour, minute, 0, 0, time.UTC) }
	current := HubStatus{
		Version:   "test",
		StartedAt: at(1, 8, 0),
		Disk:      &HubDisk{FreeBytes: 12.5 * gigabyte, TotalBytes: 40 * gigabyte},
		Database: HubDatabase{
			SizeBytes: 23 * megabyte, Connections: 1, MostConnections: 10,
			LargestTables: []DatabaseTable{{Name: "notifications", SizeBytes: 12 * megabyte}},
		},
		Storage:      []HubStorage{{Kind: "files", SizeBytes: 1.5 * gigabyte}, {Kind: "notifications", SizeBytes: 12 * megabyte}},
		LastBackupAt: new(at(4, 4, 0)),
		Push:         []PushWay{{Name: "Firebase", State: "works"}, {Name: "ntfy", State: "refused"}},
		Computers:    []HubComputer{{Name: "desk", Version: "1.2.0", Linked: true}, {Name: "book", Version: "1.1.0"}},
		Devices:      []HubDevice{{Name: "phone", AppVersion: "1.2.0", HeardAt: new(at(4, 11, 59)), BatteryAt: new(at(4, 11, 45))}},
	}
	if text := textOf(current, at(4, 12, 30)); text != wanted {
		t.Fatalf("the text is\n%s", text)
	}
}

func readStatus(t *testing.T, service *Service) HubStatus {
	t.Helper()
	response := coretest.Serve(t, service, coretest.Caller).Get("/hub/status")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	return coretest.Decode[HubStatus](t, response.Body.Bytes())
}

func storedAs(current HubStatus, kind string) int64 {
	for _, stored := range current.Storage {
		if stored.Kind == kind {
			return stored.SizeBytes
		}
	}
	return 0
}

func TestEveryTableBelongsToAKind(t *testing.T) {
	t.Parallel()
	fixture := coretest.New(databasetest.New(t))
	source := fakeSources{backupBytes: 5 * gigabyte}
	service := New(fixture.Dependencies, Sources{Computers: source, Notifications: source, Push: source, Backups: source})
	before := readStatus(t, service)
	if before.Storage[0] != (HubStorage{Kind: "backups", SizeBytes: 5 * gigabyte}) {
		t.Errorf("the largest is %+v", before.Storage[0])
	}
	for _, kind := range []string{"files", "notifications", "agents", "jobs", "notes", "devices", "audit", "imports", "changes", "database"} {
		if storedAs(before, kind) == 0 {
			t.Errorf("%s takes no room", kind)
		}
	}
	var total int64
	for _, stored := range before.Storage {
		total += stored.SizeBytes
	}
	if inside := total - storedAs(before, "backups") - storedAs(before, "changes"); inside != before.Database.SizeBytes {
		t.Errorf("the kinds of the database are %d bytes together, want %d", inside, before.Database.SizeBytes)
	}

	_, err := fixture.Dependencies.Database.Exec(t.Context(), `INSERT INTO files (device_id, name, media_type, size_bytes, received_bytes)
		VALUES ('phone1', 'half.bin', 'application/octet-stream', 9000000, 3000000)`)
	if err != nil {
		t.Fatal(err)
	}
	service.sources.Backups = fakeSources{failure: errors.New("the folder is gone")}
	after := readStatus(t, service)
	if grown := storedAs(after, "files") - storedAs(before, "files"); grown < 3_000_000 || grown > 3_500_000 {
		t.Errorf("a file that arrived in part added %d bytes", grown)
	}
	if storedAs(after, "backups") != 0 {
		t.Errorf("backups that nobody could measure take %d bytes", storedAs(after, "backups"))
	}
}

func TestTheStatusOfAHub(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 5, 4, 12, 0, 0, 0, time.UTC)
	fixture := coretest.New(databasetest.New(t))
	fixture.Dependencies.Now = func() time.Time { return now }
	fixture.Devices.Items = []core.Device{
		{ID: "n2", Name: "phone.example.ts.net", Address: netip.MustParseAddr("100.64.0.2"), Online: true, AppVersion: "1.2.0", HeardAt: now},
		{ID: "n3", Name: "router.example.ts.net"},
		{ID: "n4", Name: "tablet.example.ts.net"},
	}
	service := New(fixture.Dependencies, Sources{})
	source := fakeSources{
		computers: []core.LinkedComputer{{DeviceID: "n1", Name: "desk", Version: "1.2.0", IsLinked: true}},
		reports:   map[string]time.Time{"n4": now.Add(-time.Hour)},
		ways:      []core.PushWay{{Name: "ntfy", State: core.WayUnknown}},
	}
	service.sources = Sources{Computers: source, Notifications: source, Push: source, Backups: source}
	service.measure = func(string) (diskspace.Space, error) { return diskspace.Space{}, errors.New("no disk") }
	current := readStatus(t, service)
	if current.Disk != nil || current.LastBackupAt != nil || !current.StartedAt.Equal(now) {
		t.Errorf("the status is %+v", current)
	}
	if current.Database.SizeBytes == 0 || len(current.Database.LargestTables) != largestTables {
		t.Errorf("the database is %+v", current.Database)
	}
	if len(current.Devices) != 2 || current.Devices[0].Name != "phone" || current.Devices[1].NotificationsAt == nil {
		t.Errorf("the devices are %+v", current.Devices)
	}
	if len(current.Push) != 1 || current.Push[0].WorkedAt != nil {
		t.Errorf("push is %+v", current.Push)
	}

	source.backup = now.Add(-2 * time.Hour)
	service.sources.Backups = source
	if last := readStatus(t, service).LastBackupAt; last == nil || !last.Equal(source.backup) {
		t.Errorf("the last backup is %v, want %v", last, source.backup)
	}
}
