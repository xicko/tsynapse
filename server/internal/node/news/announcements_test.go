package news

import (
	"testing"
	"time"
)

func TestAComputerTellsWhatOnlyPhonesWereToldBefore(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.hub.unknown = append(d.hub.unknown, "/announcements")
	if pieces, failed := d.reader.read(t.Context(), []topic{announced}); len(pieces) != 0 || len(failed) != 0 {
		t.Fatalf("an older hub gave %v and %v", pieces, failed)
	}
	d.hub.unknown = nil
	const (
		alert = `{"id":"1","key":"device:n9","title":"printer","body":"went offline","category":"devices","data":{"deviceId":"n9"},"announcedAt":"2026-01-01T00:00:00Z"}`
		full  = `{"id":"2","key":"problem:disk:hub","title":"The disk is full","body":"Delete something","category":"problems","announcedAt":"2026-01-01T00:01:00Z"}`
	)
	d.hub.answers["/announcements"] = `{"items":[` + full + `,` + alert + `]}`
	pieces, failed := d.reader.read(t.Context(), []topic{announced})
	if len(pieces) != 2 || len(failed) != 0 {
		t.Fatalf("found %v and %v", pieces, failed)
	}
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if first := pieces[0]; first.Message != (Message{Title: "printer", Body: "went offline", About: About{Category: "devices", DeviceID: "n9"}}) || first.mark != (mark{name: "device:n9", at: at}) {
		t.Fatalf("the oldest is %+v", first)
	}
	if second := pieces[1]; second.About != (About{Category: "problems"}) || second.name != "problem:disk:hub" {
		t.Fatalf("the newest is %+v", second)
	}
}
