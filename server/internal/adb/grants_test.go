package adb

import (
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/adb/store"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
)

func TestGrantsAreStored(t *testing.T) {
	t.Parallel()
	pool := databasetest.New(t)
	for index, deviceID := range []string{"phone", "desk", "laptop"} {
		address := []netip.Addr{netip.AddrFrom4([4]byte{100, 64, 0, byte(index + 1)})}
		_, err := pool.Exec(t.Context(), `INSERT INTO devices (id, name, hostname, os, owner_login, addresses, tags, online, first_synced_at, synced_at)
			VALUES ($1, $1, $1, 'linux', '', $2, '{}', true, now(), now())`, deviceID, address)
		if err != nil {
			t.Fatal(err)
		}
	}
	now := time.Date(2026, 5, 4, 12, 0, 0, 0, time.UTC)
	grants := storedGrants{queries: store.New(pool), now: func() time.Time { now = now.Add(time.Second); return now }}
	for _, nodeID := range []string{"laptop", "desk", "laptop"} {
		if err := grants.allow(t.Context(), "phone", nodeID); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := grants.list(t.Context(), "phone"); err != nil || !slices.Equal(got, []string{"laptop", "desk"}) {
		t.Fatalf("grants = %q, %v", got, err)
	}
	if err := grants.deny(t.Context(), "phone", "laptop"); err != nil {
		t.Fatal(err)
	}
	if got, err := grants.list(t.Context(), "phone"); err != nil || !slices.Equal(got, []string{"desk"}) {
		t.Fatalf("grants = %q, %v", got, err)
	}
}
