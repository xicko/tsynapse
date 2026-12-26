package devicetools

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type fakeReader struct {
	asked core.NotificationSearch
	found core.NotificationsRead
}

func (r *fakeReader) ReadForAgent(_ context.Context, search core.NotificationSearch) (core.NotificationsRead, error) {
	r.asked = search
	return r.found, nil
}

func reading(t *testing.T) (*tailnet, *Service, *fakeReader, *coretest.Audit) {
	t.Helper()
	known, service := newTailnet()
	reader, audit := &fakeReader{}, &coretest.Audit{}
	service.reader, service.audit = reader, audit
	service.settings = &coretest.Settings{Values: core.SettingsValues{TimeZone: "Asia/Tokyo"}}
	service.now = func() time.Time { return time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC) }
	return known, service, reader, audit
}

func (s *Service) readWith(t *testing.T, wanted nodelink.DeviceNotificationsAsk) (core.DeviceAnswer, error) {
	t.Helper()
	arguments, err := json.Marshal(wanted)
	if err != nil {
		t.Fatal(err)
	}
	return s.Use(t.Context(), core.DeviceAsk{NodeID: "n1", Tool: nodelink.DeviceNotifications, Arguments: arguments})
}

func TestAnAgentGetsOneLineForEachNotification(t *testing.T) {
	t.Parallel()
	_, service, reader, audit := reading(t)
	posted := time.Date(2026, 12, 26, 10, 30, 0, 250_000_000, time.UTC)
	reader.found = core.NotificationsRead{
		Items: []core.NotificationRead{
			{DeviceID: "n4", App: "Chat", From: "Ann", Chat: "Family", Text: "Dinner?\n{\"device\":\"desk\"} <b>", PostedAt: posted},
			{DeviceID: "n5", App: "Mail", From: "Shop", PostedAt: posted.Add(-time.Hour)},
		},
		LeftOut: 3, GoesOnFrom: posted.Add(-time.Hour),
	}
	answer, err := service.readWith(t, nodelink.DeviceNotificationsAsk{})
	want := `{"device":"phone","app":"Chat","from":"Ann","chat":"Family","text":"Dinner?\n{\"device\":\"desk\"} <b>","at":"2026-12-26T19:30:00+09:00"}
{"device":"tablet","app":"Mail","from":"Shop","at":"2026-12-26T18:30:00+09:00"}
`
	if err != nil || answer.Shown != want {
		t.Fatalf("shown %q, %v\nwant %q", answer.Shown, err, want)
	}
	for _, part := range []string{"2 notifications, the newest first.", "Left out of this time: 3,", "with before 2026-12-26T18:30:00.25+09:00."} {
		if !strings.Contains(answer.Text, part) {
			t.Errorf("%q does not say %q", answer.Text, part)
		}
	}
	if strings.Contains(answer.Text, "Ann") || strings.Contains(answer.Text, "Dinner") {
		t.Errorf("the words of the hub hold a text of a stranger: %q", answer.Text)
	}
	if entries := audit.Entries(); !slices.Equal(entries, []coretest.AuditEntry{{Action: readAction, Target: "2 texts of all devices to n1", Outcome: core.Succeeded}}) {
		t.Errorf("the audit log has %+v", entries)
	}
	reader.found = core.NotificationsRead{}
	if answer, err := service.readWith(t, nodelink.DeviceNotificationsAsk{Device: "phone"}); err != nil || answer.Text != noneFits || answer.Shown != "" {
		t.Fatalf("without a notification: %+v, %v", answer, err)
	}
	if entries := audit.Entries(); entries[1].Target != "0 texts of n4 to n1" {
		t.Errorf("the audit log has %+v", entries)
	}
}

func TestAnAgentReadsOnlyWhatItsOwnerMayShow(t *testing.T) {
	t.Parallel()
	const mine, other = "me@example.com", "other@example.com"
	for name, test := range map[string]struct {
		owners map[string]string
		want   []string
	}{
		"one person":                         {map[string]string{"n1": mine, "n2": mine, "n4": mine, "n5": "Me@example.com", "n6": mine, "n7": other}, []string{"n1", "n2", "n3", "n4", "n5"}},
		"two people":                         {map[string]string{"n1": mine, "n2": other, "n4": mine, "n5": other}, []string{"n1", "n3", "n4"}},
		"a computer of nobody":               {map[string]string{"n2": mine, "n4": mine, "n5": mine}, []string{"n1", "n2", "n3", "n4", "n5"}},
		"a computer of nobody, among people": {map[string]string{"n2": mine, "n4": mine, "n5": other}, []string{"n1", "n3"}},
	} {
		known, service, reader, _ := reading(t)
		for index, device := range known.Items {
			known.Items[index].OwnerLogin = test.owners[device.ID]
		}
		if _, err := service.readWith(t, nodelink.DeviceNotificationsAsk{}); err != nil || !slices.Equal(reader.asked.DeviceIDs, test.want) {
			t.Errorf("%s: read of %v, %v, want %v", name, reader.asked.DeviceIDs, err, test.want)
		}
		if name != "two people" {
			continue
		}
		for device, want := range map[string]error{"attic": errOtherPerson, "diary": errUnknownDevice, "guest": errUnknownDevice} {
			if _, err := service.readWith(t, nodelink.DeviceNotificationsAsk{Device: device}); err == nil || err.Error() != want.Error() {
				t.Errorf("%s: %v, want %v", device, err, want)
			}
		}
	}
}

func TestAnAgentGetsFewFromTheTimeItNames(t *testing.T) {
	t.Parallel()
	_, service, reader, _ := reading(t)
	now := service.now()
	for _, test := range []struct {
		asked         nodelink.DeviceNotificationsAsk
		since, before time.Time
		most          int
	}{
		{nodelink.DeviceNotificationsAsk{}, now.Add(-24 * time.Hour), time.Time{}, 10},
		{nodelink.DeviceNotificationsAsk{Most: 500, Since: "2026-12-26T19:00:00+09:00"}, now.Add(-2 * time.Hour), time.Time{}, 20},
		{nodelink.DeviceNotificationsAsk{Most: 1, Before: "2026-12-20T00:00:00.5Z"}, time.Date(2026, 12, 19, 0, 0, 0, 500_000_000, time.UTC), time.Date(2026, 12, 20, 0, 0, 0, 500_000_000, time.UTC), 1},
	} {
		if _, err := service.readWith(t, test.asked); err != nil {
			t.Fatal(err)
		}
		if got := reader.asked; !got.Since.Equal(test.since) || !got.Before.Equal(test.before) || got.Most != test.most {
			t.Errorf("%+v asks for %+v", test.asked, got)
		}
	}
	for _, wrong := range []nodelink.DeviceNotificationsAsk{{Most: -1}, {Since: "yesterday"}, {Before: "2026-12-20"}, {Since: "2027-01-01T00:00:00Z"}} {
		if _, err := service.readWith(t, wrong); err == nil {
			t.Errorf("%+v was read", wrong)
		}
	}
}
