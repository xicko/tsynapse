package push

import (
	"errors"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/push/store"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestOnlyAccessForPhonesThatCheckTheSenderIsLent(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	if _, err := running.LendAccess(t.Context()); !errors.Is(err, core.ErrTooEarly) {
		t.Fatalf("before the start LendAccess() = %v", err)
	}
	running.start(t)
	until.True(t, "the start", func() bool { return running.Service.fcm.Load() != nil })
	running.register(t, map[string]string{"nOLD": "older"})
	if _, err := running.LendAccess(t.Context()); !errors.Is(err, core.ErrNoSealedPhones) || len(running.fcm.scopes(t)) != 0 {
		t.Fatalf("without a phone LendAccess() = %v after %d sign-ins", err, len(running.fcm.scopes(t)))
	}
	saved := store.SavePushTokenParams{DeviceID: "nNEW", Provider: providerFCM, Token: "sealed", Accepts: acceptsData, SealKey: sealKey()}
	if err := running.saveToken(t.Context(), saved); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		lent, err := running.LendAccess(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		want := []nodelink.LookoutPhone{{DeviceID: "nNEW", Address: "sealed"}}
		if lent.Project != fakeProject || lent.Access != fakeAccess || !slices.Equal(lent.Phones, want) || lent.LastsSeconds < 3500 || lent.LastsSeconds > 3600 {
			t.Errorf("lent %q for %d s to %d phones", lent.Project, lent.LastsSeconds, len(lent.Phones))
		}
	}
	if scopes := running.fcm.scopes(t); !slices.Equal(scopes, []string{fcmScope, fcmScope}) {
		t.Errorf("signed in for %v", scopes)
	}
	running.finish(t)
}

func TestAHubWithoutAKeyLendsNothing(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.dependencies.Config.FCMCredentialsFile = ""
	if _, err := running.LendAccess(t.Context()); !errors.Is(err, core.ErrNoPushKey) {
		t.Fatalf("LendAccess() = %v", err)
	}
}
