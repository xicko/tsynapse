package devices

import (
	"testing"
	"time"
)

func reporting(t *testing.T) *bench {
	t.Helper()
	b := newBench(t, phone(), server())
	if _, err := b.pool.Exec(t.Context(), `INSERT INTO device_facts (device_id, kind, model, system, chosen_name, app_version, reported_at)
		VALUES ($1, 'phone', 'Pixel', 'Android 16', '', '1.0', now())`, phoneID); err != nil {
		t.Fatal(err)
	}
	b.service.Heard(phoneID)
	b.look(silenceKind)
	return b
}

func TestAPhoneThatStoppedReportingIsFound(t *testing.T) {
	t.Parallel()
	b := reporting(t)
	b.clock.advance(silentAfter - time.Minute)
	if finding := b.look(silenceKind)[phoneID]; finding.Level != 0 {
		t.Fatalf("too early it found %+v", finding)
	}
	b.clock.advance(2 * time.Minute)
	finding := b.look(silenceKind)[phoneID]
	if finding.Level != 1 || finding.Title != "phone: the app no longer runs in the background" {
		t.Fatalf("found %+v", finding)
	}
	b.service.Heard(phoneID)
	if finding := b.look(silenceKind)[phoneID]; finding.Level != 0 || finding.Keeps != 0 {
		t.Fatalf("after it reported it found %+v", finding)
	}
}

func TestAPhoneThatWasOffGetsTimeToReport(t *testing.T) {
	t.Parallel()
	b := reporting(t)
	b.sync(offline(phone()), server())
	b.clock.advance(2 * day)
	if _, isNamed := b.look(silenceKind)[phoneID]; isNamed {
		t.Fatal("a phone that is off was named")
	}
	b.sync(phone(), server())
	if finding := b.look(silenceKind)[phoneID]; finding.Level != 0 || finding.Keeps != 1 {
		t.Fatalf("just back it found %+v", finding)
	}
	b.clock.advance(awakeFor)
	if finding := b.look(silenceKind)[phoneID]; finding.Level != 1 {
		t.Fatalf("after two hours it found %+v", finding)
	}
}

func TestAPhoneWithoutBatterySyncIsLeftAlone(t *testing.T) {
	t.Parallel()
	b := reporting(t)
	b.change(phoneID, map[string]any{"batterySyncEnabled": false})
	b.clock.advance(2 * day)
	if found := b.look(silenceKind); len(found) != 0 {
		t.Fatalf("found %v", found)
	}
}

func TestATailnetThatDoesNotAnswerIsFound(t *testing.T) {
	t.Parallel()
	b := newBench(t, phone())
	if finding := b.look(tailnetKind)[""]; finding.Level != 0 || finding.Keeps != 0 {
		t.Fatalf("found %+v", finding)
	}
	b.clock.advance(outdatedAfter)
	if finding := b.look(tailnetKind)[""]; finding.Level != 1 {
		t.Fatalf("found %+v", finding)
	}
	b.sync(phone())
	if finding := b.look(tailnetKind)[""]; finding.Level != 0 {
		t.Fatalf("found %+v", finding)
	}
}
