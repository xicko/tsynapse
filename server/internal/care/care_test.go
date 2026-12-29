package care

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const hub = "hub"

func TestAProblemIsToldOnceAndOnceWhenItIsOver(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.find("disk", problemOf(hub, 1))
	bench.look(1)
	bench.wantTold()
	bench.wantListed()

	bench.look(1)
	bench.wantTold("hub is wrong: Mend it.")
	bench.start()
	bench.look(5)
	bench.wantTold()
	bench.wantListed("hub is wrong")

	bench.find("disk", fine(hub))
	bench.look(1)
	bench.wantTold()
	bench.wantListed("hub is wrong")
	bench.look(1)
	bench.wantTold("Solved: hub works again.")
	bench.wantListed()
	bench.start()
	bench.look(5)
	bench.wantTold()

	sent := bench.Push.Sent()
	if sent[0].Key != sent[1].Key || sent[0].Category != core.CategoryProblems {
		t.Errorf("the messages %+v and %+v do not replace each other", sent[0], sent[1])
	}
	want := []events.Type{events.ProblemUpdated, events.ProblemUpdated}
	if got := bench.Events.Published(); !slices.Equal(got, want) {
		t.Errorf("events = %v, want %v", got, want)
	}
}

func TestASingleLookProvesNothing(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	for range 4 {
		bench.find("disk", problemOf(hub, 1))
		bench.look(1)
		bench.find("disk", fine(hub))
		bench.look(1)
	}
	bench.wantTold()

	certain := problemOf(hub, 1)
	certain.Sure = true
	bench.find("disk", certain)
	bench.look(1)
	bench.wantTold("hub is wrong: Mend it.")
	for range 4 {
		bench.find("disk", fine(hub))
		bench.look(1)
		bench.find("disk", problemOf(hub, 1))
		bench.look(1)
	}
	bench.wantTold()
}

func TestAWorseProblemIsToldAgainAndABetterOneIsNot(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	for _, level := range []int32{1, 2, 1, 1, 2} {
		bench.find("key", problemOf(hub, level))
		bench.look(3)
	}
	sentence := "hub is wrong: Mend it."
	bench.wantTold(sentence, sentence, sentence)
}

func TestAProblemNearItsLimitStaysAsItIs(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	near := fine(hub)
	near.Keeps = 1
	bench.find("disk", near)
	bench.look(3)
	bench.wantListed()

	bench.find("disk", problemOf(hub, 1))
	bench.look(2)
	bench.wantTold("hub is wrong: Mend it.")
	bench.find("disk", near)
	bench.look(5)
	bench.wantListed("hub is wrong")
	bench.wantTold()
}

func TestAProblemThatStaysIsToldAgainAfterAWeek(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.find("disk", problemOf("disk", 1))
	bench.find("key", problemOf("key", 1))
	bench.look(2)
	bench.wantTold("2 things need attention: disk is wrong\nkey is wrong")
	bench.now = bench.now.Add(6 * 24 * time.Hour)
	bench.look(1)
	bench.wantTold()
	bench.now = bench.now.Add(24 * time.Hour)
	bench.look(3)
	bench.wantTold("disk is wrong: Mend it.")
}

func TestAProblemThatReturnsWithinADayIsListedAndNotTold(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.find("disk", problemOf(hub, 1))
	bench.look(2)
	bench.find("disk", fine(hub))
	bench.look(2)
	bench.wantTold("hub is wrong: Mend it.", "Solved: hub works again.")

	bench.find("disk", problemOf(hub, 1))
	bench.look(2)
	bench.wantListed("hub is wrong")
	bench.find("disk", fine(hub))
	bench.look(2)
	bench.wantTold()

	bench.now = bench.now.Add(25 * time.Hour)
	bench.find("disk", problemOf(hub, 1))
	bench.look(2)
	bench.wantTold("hub is wrong: Mend it.")
}

func TestAProblemOfTheDayIsToldEachTimeAndNotOnItsDevice(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.service = New(bench.Dependencies, []core.Check{
		{Kind: "battery", Label: wording.AsIs("A battery is nearly empty"), Once: true, AgainEachTime: true, OnlyElsewhere: true, Look: bench.answer("battery")},
	})
	low, charged := problemOf("phone", 1), core.Finding{DeviceID: "phone"}
	low.DeviceID = "phone"
	for range 2 {
		bench.find("battery", low)
		bench.look(3)
		bench.wantTold("phone is wrong: Mend it.")
		bench.find("battery", charged)
		bench.look(3)
		bench.wantTold()
	}
	sent := bench.Push.Sent()
	if sent[0].ExcludeDeviceID != "phone" {
		t.Errorf("the device itself hears it too: %+v", sent[0])
	}

	other := problemOf("tablet", 1)
	other.DeviceID = "tablet"
	bench.find("battery", low, other)
	bench.look(2)
	bench.wantTold("2 things need attention: phone is wrong\ntablet is wrong")
	if both := bench.Push.Sent()[2]; both.ExcludeDeviceID != "" {
		t.Errorf("a message about two devices leaves one out: %+v", both)
	}
}

func TestAnUrgentProblemIsToldAloneAndEachTime(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	urgent := problemOf(hub, 1)
	urgent.Urgent = true
	bench.find("disk", urgent, problemOf("a", 1), problemOf("b", 1))
	bench.look(2)
	bench.wantTold("hub is wrong: Mend it.", "2 things need attention: a is wrong\nb is wrong")
	bench.wantListed("hub is wrong", "a is wrong", "b is wrong")
	if !bench.Push.Sent()[0].Urgent {
		t.Error("the message is not urgent")
	}
	bench.find("disk", fine(hub), fine("a"), fine("b"))
	bench.look(2)
	bench.wantTold("Solved: a works again.\nb works again.\nhub works again.")
	bench.find("disk", urgent)
	bench.look(2)
	bench.wantTold("hub is wrong: Mend it.")
}

func TestASubjectThatIsGoneEndsWithoutAWord(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.find("disk", problemOf("computer", 1))
	bench.look(2)
	bench.wantTold("computer is wrong: Mend it.")
	bench.find("disk")
	bench.look(3)
	bench.wantTold()
	bench.wantListed()
}

func TestMessagesAboutWhatIsOverLeaveThePhones(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	wantWithdrawn := func(want ...string) {
		t.Helper()
		if got := bench.Push.Withdrawn(); !slices.Equal(got, want) {
			t.Fatalf("withdrawn %q, want %q", got, want)
		}
	}
	bench.find("disk", problemOf("a", 1), problemOf("b", 1), problemOf("c", 1))
	bench.find("key", problemOf("d", 1))
	bench.look(2)
	bench.wantTold("4 things need attention: a is wrong\nb is wrong\nc is wrong\nd is wrong")
	bench.find("disk", fine("a"), problemOf("b", 1), problemOf("c", 1))
	bench.look(3)
	bench.wantTold("Solved: a works again.")
	wantWithdrawn()

	bench.find("disk", fine("b"), fine("c"))
	bench.look(3)
	bench.wantTold("Solved: b works again.\nc works again.")
	wantWithdrawn("problem:disk:b", "problem:disk:c")

	bench.find("key")
	bench.look(3)
	bench.wantTold()
	wantWithdrawn("problem:disk:b", "problem:disk:c", "problem:key:d", allKey)
}

func TestACheckThatFailsChangesNothing(t *testing.T) {
	t.Parallel()
	for name, problem := range map[string]error{"fails": errAway, "too early": core.ErrTooEarly} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bench := newBench(t)
			bench.find("disk", problemOf(hub, 1))
			bench.look(2)
			bench.wantTold("hub is wrong: Mend it.")
			bench.find("disk", fine(hub))
			bench.err = problem
			bench.look(5)
			bench.wantTold()
			bench.wantListed("hub is wrong")
		})
	}
}

func TestAMutedKindIsListedAndNotTold(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.muteDisk(true)
	bench.muteDisk(true)
	bench.find("disk", problemOf(hub, 1))
	bench.look(2)
	bench.wantTold()
	if listed := bench.list(); len(listed.Items) != 1 || !listed.Items[0].Muted || !listed.Kinds[0].Muted || listed.Kinds[1].Muted {
		t.Fatalf("listed %+v", listed)
	}

	bench.muteDisk(false)
	bench.look(1)
	bench.wantTold("hub is wrong: Mend it.")
	bench.muteDisk(true)
	bench.find("disk", fine(hub))
	bench.look(3)
	bench.muteDisk(false)
	bench.look(3)
	bench.wantTold()

	coretest.WantStatus(t, bench.api.Patch("/problem-kinds/weather", map[string]any{"muted": true}).Code, http.StatusNotFound)
	want := coretest.AuditEntry{Action: muteAction, Target: "disk", Outcome: core.Succeeded}
	if entries := bench.Audit.Entries(); len(entries) != 5 || entries[0] != want {
		t.Errorf("audit = %+v", entries)
	}
}

func TestOnlyAPersonMutesAProblem(t *testing.T) {
	t.Parallel()
	machine := coretest.Serve(t, newBench(t).service, coretest.Machine)
	coretest.WantStatus(t, machine.Patch("/problem-kinds/disk", map[string]any{"muted": true}).Code, http.StatusForbidden)
	coretest.WantStatus(t, machine.Get("/problems").Code, http.StatusOK)
}
