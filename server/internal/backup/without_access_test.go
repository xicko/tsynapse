package backup

import (
	"bytes"
	"slices"
	"testing"
)

const whoHasNoAccess = "SELECT concat_ws(' ', id, uses_hub, access_taken_by) FROM devices WHERE access_taken_at IS NOT NULL ORDER BY id"

func TestARestoreGivesNoLostPhoneItsAccessBack(t *testing.T) {
	t.Parallel()
	place := newPlace(t)
	place.fill(t)
	saved := place.save(t)
	for _, statement := range []string{
		`INSERT INTO devices (id, name, hostname, os, owner_login, addresses, online, uses_hub) VALUES
			('nTABLET4CNTRL', 'tablet.example.ts.net', 'tablet', 'android', 'me@example.com', '{100.64.0.9}', true, true)`,
		"UPDATE devices SET access_taken_at = now(), access_taken_by = 'desk', uses_hub = true WHERE id IN ('nPHONE1CNTRL', 'nTABLET4CNTRL')",
	} {
		place.run(t, statement)
	}
	place.leave(t)

	restored, err := Restore(t.Context(), place.Place, bytes.NewReader(saved), Options{Replace: true})
	if err != nil {
		t.Fatal(err)
	}
	if allowed := restored.Allowed; !allowed.KnowsLostPhones || !slices.Equal(allowed.WithoutAccess, []string{"phone.example.ts.net", "tablet.example.ts.net"}) {
		t.Errorf("the restore told %+v", allowed)
	}
	if got, want := place.list(t, whoHasNoAccess), []string{"nPHONE1CNTRL t desk", "nTABLET4CNTRL t desk"}; !slices.Equal(got, want) {
		t.Errorf("without access are %q, want %q", got, want)
	}
}

func TestANewServerSaysThatItKnowsNoLostPhone(t *testing.T) {
	t.Parallel()
	source, target := newPlace(t), newEmptyPlace(t)
	source.fill(t)
	source.run(t, "UPDATE devices SET access_taken_at = now(), access_taken_by = 'desk' WHERE id = 'nPHONE1CNTRL'")

	restored, err := Restore(t.Context(), target.Place, bytes.NewReader(source.save(t)), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if restored.Allowed.KnowsLostPhones {
		t.Error("a new server says that it knows every lost phone")
	}
	if got := target.list(t, whoHasNoAccess); len(got) != 1 {
		t.Errorf("the backup knew one lost phone, and the hub knows %q", got)
	}
}
