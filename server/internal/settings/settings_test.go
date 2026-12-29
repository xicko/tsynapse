package settings

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func TestSettings(t *testing.T) {
	t.Parallel()
	fixture := coretest.New(databasetest.New(t))
	service := New(fixture.Dependencies)
	api := coretest.Serve(t, service, coretest.Caller)

	response := api.Get("/settings")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if got := coretest.Decode[Settings](t, response.Body.Bytes()); !got.AlertsEnabled || !got.WakeEnabled || !got.QuietWhileInUse {
		t.Fatalf("unexpected defaults %+v", got)
	}

	response = api.Patch("/settings", map[string]any{"wakeEnabled": false})
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if got := coretest.Decode[Settings](t, response.Body.Bytes()); !got.AlertsEnabled || got.WakeEnabled {
		t.Fatalf("unexpected settings %+v", got)
	}
	if !slices.Contains(fixture.Events.Published(), events.SettingsUpdated) {
		t.Fatal("the change was not published")
	}

	current, err := service.Current(t.Context())
	if err != nil || current.WakeEnabled {
		t.Fatalf("Current() = %+v, %v", current, err)
	}

	coretest.WantStatus(t, api.Patch("/settings", map[string]any{"quietWhileInUse": false}).Code, http.StatusOK)
	if current, err = service.Current(t.Context()); err != nil || current.QuietWhileInUse || !current.AlertsEnabled {
		t.Fatalf("Current() = %+v, %v", current, err)
	}

	if current.RingsOnPhoneInUse {
		t.Fatal("one phone rings alone although nobody chose it")
	}
	coretest.WantStatus(t, api.Patch("/settings", map[string]any{"ringsOnPhoneInUse": true}).Code, http.StatusOK)
	if current, err = service.Current(t.Context()); err != nil || !current.RingsOnPhoneInUse {
		t.Fatalf("Current() = %+v, %v", current, err)
	}

	response = api.Patch("/settings", map[string]any{"unknown": true})
	coretest.WantStatus(t, response.Code, http.StatusUnprocessableEntity)
}

func TestTheTimeForAnAnswerHasLimits(t *testing.T) {
	t.Parallel()
	fixture := coretest.New(databasetest.New(t))
	service := New(fixture.Dependencies)
	api := coretest.Serve(t, service, coretest.Caller)
	wantMinutes := func(want int32) {
		t.Helper()
		response := api.Get("/settings")
		coretest.WantStatus(t, response.Code, http.StatusOK)
		current, err := service.Current(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if got := coretest.Decode[Settings](t, response.Body.Bytes()).AgentAnswerMinutes; got != want || current.AgentAnswer != time.Duration(want)*time.Minute {
			t.Fatalf("an agent waits %d minutes and %s, want %d minutes", got, current.AgentAnswer, want)
		}
	}
	wantMinutes(480)
	for _, minutes := range []int{-1, 0, 9, 1441} {
		coretest.WantStatus(t, api.Patch("/settings", map[string]any{"agentAnswerMinutes": minutes}).Code, http.StatusUnprocessableEntity)
	}
	wantMinutes(480)
	for _, minutes := range []int32{10, 1440, 60} {
		coretest.WantStatus(t, api.Patch("/settings", map[string]any{"agentAnswerMinutes": minutes}).Code, http.StatusOK)
		wantMinutes(minutes)
	}
	coretest.WantStatus(t, api.Patch("/settings", map[string]any{"wakeEnabled": true}).Code, http.StatusOK)
	wantMinutes(60)
}

type turns struct {
	told []bool
}

func (t *turns) SuggestionsTurned(_ context.Context, on bool) {
	t.told = append(t.told, on)
}

type forgetful struct {
	times, pictures int
}

func (f *forgetful) ForgetUnpinned() {
	f.times++
}

func (f *forgetful) ForgetPictures() {
	f.pictures++
}

func TestTheClipboardIsSharedOnlyAfterTheOwnerTurnsItOn(t *testing.T) {
	t.Parallel()
	fixture := coretest.New(databasetest.New(t))
	service := New(fixture.Dependencies)
	clipboard := &forgetful{}
	service.UseClipboard(clipboard)
	api := coretest.Serve(t, service, coretest.Caller)
	for _, want := range []bool{false, true, false} {
		current, err := service.Current(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if shown := coretest.Decode[Settings](t, api.Get("/settings").Body.Bytes()).ClipboardShared; shown != want || current.ClipboardShared != want {
			t.Fatalf("shared is %v and %v, want %v", shown, current.ClipboardShared, want)
		}
		coretest.WantStatus(t, api.Patch("/settings", map[string]any{"clipboardShared": !want}).Code, http.StatusOK)
	}
	if clipboard.times != 1 {
		t.Fatalf("the clipboard was emptied %d times, want once", clipboard.times)
	}
}

func TestCopiedPicturesAreSharedOnlyAfterTheOwnerTurnsThemOn(t *testing.T) {
	t.Parallel()
	fixture := coretest.New(databasetest.New(t))
	service := New(fixture.Dependencies)
	clipboard := &forgetful{}
	service.UseClipboard(clipboard)
	api := coretest.Serve(t, service, coretest.Caller)
	for _, want := range []bool{false, true, false} {
		current, err := service.Current(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if shown := coretest.Decode[Settings](t, api.Get("/settings").Body.Bytes()).ClipboardPictures; shown != want || current.ClipboardPictures != want {
			t.Fatalf("shared is %v and %v, want %v", shown, current.ClipboardPictures, want)
		}
		coretest.WantStatus(t, api.Patch("/settings", map[string]any{"clipboardPictures": !want}).Code, http.StatusOK)
	}
	for _, want := range []bool{false, true} {
		current, err := service.Current(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if shown := coretest.Decode[Settings](t, api.Get("/settings").Body.Bytes()).ClipboardPicturesByThemselves; shown != want || current.ClipboardPicturesByThemselves != want {
			t.Fatalf("they go by themselves is %v and %v, want %v", shown, current.ClipboardPicturesByThemselves, want)
		}
		coretest.WantStatus(t, api.Patch("/settings", map[string]any{"clipboardPicturesByThemselves": !want}).Code, http.StatusOK)
	}
	if clipboard.pictures != 1 || clipboard.times != 0 {
		t.Fatalf("the pictures were forgotten %d times and everything %d times, want only the pictures, once", clipboard.pictures, clipboard.times)
	}
}

func TestAgentsGoOnUntilTheOwnerTurnsItOff(t *testing.T) {
	t.Parallel()
	fixture := coretest.New(databasetest.New(t))
	service := New(fixture.Dependencies)
	api := coretest.Serve(t, service, coretest.Caller)
	for _, want := range []bool{true, false} {
		current, err := service.Current(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		shown := coretest.Decode[map[string]any](t, api.Get("/settings").Body.Bytes())["agentsGoOn"]
		if shown != want || current.AgentsGoOn != want {
			t.Fatalf("agents go on: shown %v, used %t, want %t", shown, current.AgentsGoOn, want)
		}
		coretest.WantStatus(t, api.Patch("/settings", map[string]any{"agentsGoOn": false}).Code, http.StatusOK)
	}
}

func TestTheOwnerChoosesHowLongAgentsAreRemembered(t *testing.T) {
	t.Parallel()
	fixture := coretest.New(databasetest.New(t))
	service := New(fixture.Dependencies)
	api := coretest.Serve(t, service, coretest.Caller)
	wantDays := func(want int32) {
		t.Helper()
		current, err := service.Current(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		shown := coretest.Decode[map[string]any](t, api.Get("/settings").Body.Bytes())["agentHistoryDays"]
		if shown != float64(want) || current.AgentHistory != time.Duration(want)*24*time.Hour {
			t.Fatalf("output is kept %v days and %s, want %d days", shown, current.AgentHistory, want)
		}
	}
	wantDays(90)
	coretest.WantStatus(t, api.Patch("/settings", map[string]any{"agentHistoryDays": -1}).Code, http.StatusUnprocessableEntity)
	for _, days := range []int32{30, 0, 365} {
		coretest.WantStatus(t, api.Patch("/settings", map[string]any{"agentHistoryDays": days}).Code, http.StatusOK)
		wantDays(days)
	}
}

func TestTheMorningHasATimeAndAZone(t *testing.T) {
	t.Parallel()
	fixture := coretest.New(databasetest.New(t))
	service := New(fixture.Dependencies)
	api := coretest.Serve(t, service, coretest.Caller)
	wantMorning := func(at, zone string) {
		t.Helper()
		current, err := service.Current(t.Context())
		if err != nil || current.MorningAt != at || current.TimeZone != zone {
			t.Fatalf("Current() = %+v, %v", current, err)
		}
	}
	wantMorning("07:30", "")
	coretest.WantStatus(t, api.Patch("/settings", map[string]any{"timeZone": "Asia/Tokyo"}).Code, http.StatusOK)
	coretest.WantStatus(t, api.Patch("/settings", map[string]any{"morningAt": "06:05"}).Code, http.StatusOK)
	wantMorning("06:05", "Asia/Tokyo")
	for _, wrong := range []map[string]any{{"morningAt": "24:00"}, {"morningAt": "7:30"}, {"timeZone": "Local"}, {"timeZone": "Moon/Base"}, {"timeZone": ""}} {
		coretest.WantStatus(t, api.Patch("/settings", wrong).Code, http.StatusUnprocessableEntity)
	}
	coretest.WantStatus(t, api.Patch("/settings", map[string]any{"morningAt": ""}).Code, http.StatusOK)
	wantMorning("", "Asia/Tokyo")
}

func TestNoAgentSumsUpUntilTheOwnerSaysSo(t *testing.T) {
	t.Parallel()
	fixture := coretest.New(databasetest.New(t))
	service := New(fixture.Dependencies)
	hand := &trustedHand{reason: "only a phone or tablet can allow this"}
	service.UseGivers(hand)
	api := coretest.Serve(t, service, coretest.Caller)
	coretest.WantStatus(t, api.Patch("/settings", map[string]any{"sumUpNotifications": true}).Code, http.StatusForbidden)
	hand.reason = ""
	for _, want := range []bool{false, true} {
		current, err := service.Current(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		shown := coretest.Decode[Settings](t, api.Get("/settings").Body.Bytes()).SumUpNotifications
		if shown != want || current.SumUpNotifications != want {
			t.Fatalf("an agent sums up: shown %t, used %t, want %t", shown, current.SumUpNotifications, want)
		}
		coretest.WantStatus(t, api.Patch("/settings", map[string]any{"sumUpNotifications": true}).Code, http.StatusOK)
	}
	if entries := fixture.Audit.Entries(); len(entries) != 3 || entries[0].Outcome != core.Refused || entries[1].Action != summariesAction || entries[1].Target != "on" {
		t.Fatalf("the audit log has %+v", entries)
	}
}

func TestFinishedWorktreesGoUntilTheOwnerSaysNo(t *testing.T) {
	t.Parallel()
	service := New(coretest.New(databasetest.New(t)).Dependencies)
	api := coretest.Serve(t, service, coretest.Caller)
	for _, want := range []bool{true, false} {
		current, err := service.Current(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		shown := coretest.Decode[Settings](t, api.Get("/settings").Body.Bytes()).RemoveDoneWorktrees
		if shown != want || current.RemoveDoneWorktrees != want {
			t.Fatalf("they are removed: shown %t, used %t, want %t", shown, current.RemoveDoneWorktrees, want)
		}
		coretest.WantStatus(t, api.Patch("/settings", map[string]any{"removeDoneWorktrees": false}).Code, http.StatusOK)
	}
}

type trustedHand struct{ reason string }

func (h *trustedHand) WhyNotGiver(context.Context, identity.Caller) (string, error) {
	return h.reason, nil
}

func TestOnlyATrustedDeviceLetsAgentsReadNotifications(t *testing.T) {
	t.Parallel()
	fixture := coretest.New(databasetest.New(t))
	service := New(fixture.Dependencies)
	hand := &trustedHand{}
	service.UseGivers(hand)
	api := coretest.Serve(t, service, coretest.Caller)
	wants := func(want bool) {
		t.Helper()
		current, err := service.Current(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if shown := coretest.Decode[Settings](t, api.Get("/settings").Body.Bytes()).AgentsReadNotifications; shown != want || current.AgentsReadNotifications != want {
			t.Fatalf("agents read notifications: shown %t, used %t, want %t", shown, current.AgentsReadNotifications, want)
		}
	}
	wants(false)
	hand.reason = "only a phone or tablet can allow this"
	coretest.WantStatus(t, api.Patch("/settings", map[string]any{"agentsReadNotifications": true, "wakeEnabled": false}).Code, http.StatusForbidden)
	wants(false)
	hand.reason = ""
	coretest.WantStatus(t, api.Patch("/settings", map[string]any{"agentsReadNotifications": true}).Code, http.StatusOK)
	wants(true)
	hand.reason = "only a phone or tablet can allow this"
	coretest.WantStatus(t, api.Patch("/settings", map[string]any{"agentsReadNotifications": false}).Code, http.StatusOK)
	wants(false)
	want := []coretest.AuditEntry{{Action: readingAction, Target: "on", Outcome: core.Refused}, {Action: readingAction, Target: "on", Outcome: core.Succeeded}, {Action: readingAction, Target: "off", Outcome: core.Succeeded}}
	if entries := fixture.Audit.Entries(); !slices.Equal(entries, want) {
		t.Fatalf("the audit log has %+v", entries)
	}
}

func TestAgentsSuggestNoMessageUntilTheOwnerTurnsItOn(t *testing.T) {
	t.Parallel()
	fixture := coretest.New(databasetest.New(t))
	service, turned := New(fixture.Dependencies), &turns{}
	service.UseSuggestions(turned)
	api := coretest.Serve(t, service, coretest.Caller)
	for _, want := range []bool{false, true, false} {
		current, err := service.Current(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if shown := coretest.Decode[Settings](t, api.Get("/settings").Body.Bytes()).AgentsSuggestMessages; shown != want || current.AgentsSuggestMessages != want {
			t.Fatalf("agents suggest messages: shown %v, used %t, want %t", shown, current.AgentsSuggestMessages, want)
		}
		coretest.WantStatus(t, api.Patch("/settings", map[string]any{"wakeEnabled": true}).Code, http.StatusOK)
		coretest.WantStatus(t, api.Patch("/settings", map[string]any{"agentsSuggestMessages": !want}).Code, http.StatusOK)
	}
	if !slices.Equal(turned.told, []bool{true, false, true}) {
		t.Fatalf("the agents were told %v", turned.told)
	}
}

func TestOnlyAPersonChangesTheSettings(t *testing.T) {
	t.Parallel()
	service := New(coretest.New(databasetest.New(t)).Dependencies)
	machine := coretest.Serve(t, service, coretest.Machine)

	for _, change := range []map[string]any{{"alertsEnabled": false}, {"agentPolicies": map[string]any{"claude": "auto"}}, {"agentPolicyExceptions": map[string]any{"desk": "auto"}}} {
		coretest.WantStatus(t, machine.Patch("/settings", change).Code, http.StatusForbidden)
	}
	response := machine.Get("/settings")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if got := coretest.Decode[Settings](t, response.Body.Bytes()); !got.AlertsEnabled || len(got.AgentPolicies) != 0 || len(got.AgentPolicyExceptions) != 0 {
		t.Fatalf("a machine changed the settings to %+v", got)
	}
}

func TestOnlyATrustedDeviceLetsComputersApprove(t *testing.T) {
	t.Parallel()
	service := New(coretest.New(databasetest.New(t)).Dependencies)
	hand := &trustedHand{reason: "only a phone or tablet can allow this"}
	service.UseGivers(hand)
	api := coretest.Serve(t, service, coretest.Caller)
	for _, step := range []struct {
		reason     string
		on         bool
		want       int
		mayApprove bool
	}{
		{"only a phone or tablet can allow this", true, http.StatusForbidden, false},
		{"", true, http.StatusOK, true},
		{"only a phone or tablet can allow this", false, http.StatusOK, false},
	} {
		hand.reason = step.reason
		coretest.WantStatus(t, api.Patch("/settings", map[string]any{"computersApprove": step.on}).Code, step.want)
		if current, err := service.Current(t.Context()); err != nil || current.ComputersApprove != step.mayApprove {
			t.Fatalf("after %+v computers may approve: %t, %v", step, current.ComputersApprove, err)
		}
	}
}
