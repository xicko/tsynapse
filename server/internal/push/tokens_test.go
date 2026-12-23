package push

import (
	"maps"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/push/store"
)

func newTokenService(t *testing.T) *Service {
	t.Helper()
	return New(coretest.New(databasetest.New(t)).Dependencies)
}

func notificationToken(deviceID, token string) store.SavePushTokenParams {
	return store.SavePushTokenParams{DeviceID: deviceID, Provider: providerFCM, Token: token, Accepts: acceptsNotification}
}

func register(t *testing.T, service *Service, tokens map[string]string) {
	t.Helper()
	for deviceID, token := range tokens {
		if err := service.saveToken(t.Context(), notificationToken(deviceID, token)); err != nil {
			t.Fatal(err)
		}
	}
}

func registered(t *testing.T, service *Service) map[string]string {
	t.Helper()
	rows, err := service.dependencies.Database.Query(t.Context(), "SELECT device_id, token FROM push_tokens")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	tokens := map[string]string{}
	for rows.Next() {
		var deviceID, token string
		if err := rows.Scan(&deviceID, &token); err != nil {
			t.Fatal(err)
		}
		tokens[deviceID] = token
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return tokens
}

func TestOnlyTheDeviceItselfSetsAndDeletesItsToken(t *testing.T) {
	t.Parallel()
	service := newTokenService(t)
	api := coretest.Serve(t, service, coretest.Caller)
	register(t, service, map[string]string{"n2": "other"})

	coretest.WantStatus(t, api.Put("/devices/n1/push-tokens/fcm", map[string]any{"token": "first"}).Code, http.StatusNoContent)
	coretest.WantStatus(t, api.Put("/devices/n1/push-tokens/fcm", map[string]any{"token": "second"}).Code, http.StatusNoContent)
	coretest.WantStatus(t, api.Put("/devices/n2/push-tokens/fcm", map[string]any{"token": "stolen"}).Code, http.StatusForbidden)
	coretest.WantStatus(t, api.Delete("/devices/n2/push-tokens/fcm").Code, http.StatusForbidden)
	if got := registered(t, service); !maps.Equal(got, map[string]string{"n1": "second", "n2": "other"}) {
		t.Fatalf("stored %v", got)
	}

	for range 2 {
		coretest.WantStatus(t, api.Delete("/devices/n1/push-tokens/fcm").Code, http.StatusNoContent)
	}
	if got := registered(t, service); !maps.Equal(got, map[string]string{"n2": "other"}) {
		t.Fatalf("stored %v after the delete", got)
	}
}

func TestBadTokensAreRefused(t *testing.T) {
	t.Parallel()
	service := newTokenService(t)
	api := coretest.Serve(t, service, coretest.Caller)
	for name, body := range map[string]map[string]any{
		"empty":     {"token": ""},
		"missing":   {},
		"null byte": {"token": "a\x00b"},
		"space":     {"token": "a b"},
		"new line":  {"token": "a\n"},
		"not ASCII": {"token": "é"},
		"too long":  {"token": strings.Repeat("a", 4097)},
		"unknown":   {"token": "a", "deviceId": "n2"},
	} {
		if code := api.Put("/devices/n1/push-tokens/fcm", body).Code; code != http.StatusUnprocessableEntity {
			t.Errorf("%s: status = %d", name, code)
		}
	}
	coretest.WantStatus(t, api.Put("/devices/n1/push-tokens/apns", map[string]any{"token": "a"}).Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, api.Put("/devices/n1/push-tokens/fcm", map[string]any{"token": strings.Repeat("a", 4096)}).Code, http.StatusNoContent)
}

func TestATokenBelongsToOneDevice(t *testing.T) {
	t.Parallel()
	service := newTokenService(t)
	register(t, service, map[string]string{"n1": "phone"})
	register(t, service, map[string]string{"n2": "phone"})
	if got := registered(t, service); !maps.Equal(got, map[string]string{"n2": "phone"}) {
		t.Fatalf("stored %v", got)
	}

	var writers sync.WaitGroup
	for _, deviceID := range strings.Fields("a b c d e f g h") {
		writers.Go(func() {
			if err := service.saveToken(t.Context(), notificationToken(deviceID, "phone")); err != nil {
				t.Error(err)
			}
		})
	}
	writers.Wait()
	if got := registered(t, service); len(got) != 1 {
		t.Fatalf("racing devices share a token: %v", got)
	}
}
