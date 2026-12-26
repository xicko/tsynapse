//go:build unix

package adb

import (
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
)

func TestThePhonesLeaveTheUsualServerOnce(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.ListCables(
		"100.64.0.7:5555 device transport_id:1",
		"[fd7a:115c:a1e0::7]:5555 offline transport_id:2",
		"192.0.2.20:5555 device transport_id:3",
		"USB0123 device usb:1-1 transport_id:4",
	)
	settings := config.Node{ADBPath: phone.Path, StateDir: t.TempDir()}
	for range 2 {
		executor := New(settings, slog.New(slog.DiscardHandler))
		t.Cleanup(executor.Close)
		if err := executor.leaveUsualServer(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"devices -l", "disconnect 100.64.0.7:5555", "disconnect [fd7a:115c:a1e0::7]:5555"}
	if calls := phone.CallsThatSeeCables(); !slices.Equal(calls, want) || len(phone.Calls()) != len(want) {
		t.Fatalf("the usual server got %q, want %q", calls, want)
	}
}

func TestWithoutAdbNoPhoneCountsAsMoved(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	executor := New(config.Node{ADBPath: filepath.Join(folder, "adb"), StateDir: folder}, slog.New(slog.DiscardHandler))
	t.Cleanup(executor.Close)
	if err := executor.leaveUsualServer(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(folder, leftUsualServer)); err == nil {
		t.Fatal("without adb the phones count as moved")
	}
}

func TestAUsualServerStartedByTheNodeConnectsToNothingByItself(t *testing.T) {
	executor := newExecutor(t, adbtest.New(t).Path)
	const none = "ADB_MDNS_AUTO_CONNECT=0"
	environment, release, err := executor.environmentFor(t.Context(), false)
	if err != nil || !slices.Contains(environment, none) {
		t.Fatalf("the usual server may connect by itself: %v", err)
	}
	release()
	const chosen = "ADB_MDNS_AUTO_CONNECT=adb-tls-connect"
	t.Setenv("ADB_MDNS_AUTO_CONNECT", "adb-tls-connect")
	environment, release, err = executor.environmentFor(t.Context(), false)
	if err != nil || slices.Index(environment, chosen) < slices.Index(environment, none) {
		t.Fatalf("the choice of the owner does not count: %v", err)
	}
	release()
}
