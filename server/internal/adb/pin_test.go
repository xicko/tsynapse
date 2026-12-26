//go:build unix

package adb

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const secret = "73914682"

var unlockSteps = []string{
	"[keyevent][KEYCODE_WAKEUP]",
	"[swipe][540][1920][540][480][300]",
	"[text][" + secret + "]",
	"[keyevent][KEYCODE_ENTER]",
}

func (p *phoneTest) unlock(t *testing.T, status int, arguments ...any) {
	t.Helper()
	response := p.Post("/devices/phone/adb/unlock", arguments...)
	coretest.WantStatus(t, response.Code, status)
	p.wantSecretHidden(t, response.Body.String())
}

func (p *phoneTest) wantSecretHidden(t *testing.T, body string) {
	t.Helper()
	for place, content := range map[string]string{
		"the answer":           body,
		"the log":              p.logs.String(),
		"the arguments of adb": strings.Join(p.phone.Calls(), "\n"),
	} {
		if strings.Contains(content, secret) {
			t.Errorf("the PIN is in %s: %s", place, content)
		}
	}
	for _, entry := range p.fixture.Audit.Entries() {
		if strings.Contains(entry.Action+entry.Target, secret) {
			t.Errorf("the PIN is in the audit log: %+v", entry)
		}
	}
	if len(p.events.published) != 0 {
		t.Errorf("unlocking published %q", p.events.published)
	}
}

func keyguard(showing, occluded, live bool) string {
	return fmt.Sprintf("  KeyguardServiceDelegate\n    showing=%t\n    occluded=%t\n    secure=true\n    KeyguardStateMonitor\n      mIsShowing=%t", showing, occluded, live)
}

func TestUnlockTypesThePINWithoutShowingIt(t *testing.T) {
	t.Parallel()
	for name, dump := range map[string]string{
		"locked":          keyguard(true, false, true),
		"no live reading": "  KeyguardServiceDelegate\n    showing=true\n    secure=true",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			test := servePhone(t, "")
			test.phone.Keyguard(dump)
			test.phone.KeyguardAfterPIN(1, keyguard(false, false, false))
			test.unlock(t, http.StatusNoContent, map[string]any{"pin": secret})
			if got := test.phone.Inputs(); !slices.Equal(got, unlockSteps) {
				t.Fatalf("the phone received %q, want %q", got, unlockSteps)
			}
			wantAudit(t, test.fixture, "adb.unlock", core.Succeeded)
		})
	}
}

func TestUnlockStopsOnceTheLockScreenIsNotInFront(t *testing.T) {
	t.Parallel()
	const unknown = "WINDOW MANAGER POLICY STATE"
	for name, test := range map[string]struct {
		before string
		after  map[string]string
		steps  int
		status int
	}{
		"unlocked before":                   {before: keyguard(false, false, false), steps: 1, status: http.StatusNoContent},
		"unlocked before by a live reading": {before: keyguard(true, false, false), steps: 1, status: http.StatusNoContent},
		"unlocked by the swipe":             {before: keyguard(true, false, true), after: map[string]string{"swipe": keyguard(false, false, false)}, steps: 2, status: http.StatusNoContent},
		"unlocked by the last digit":        {before: keyguard(true, false, true), after: map[string]string{"text": keyguard(false, false, false)}, steps: 3, status: http.StatusNoContent},
		"an app covers it":                  {before: keyguard(true, true, true), steps: 1, status: http.StatusBadGateway},
		"an app covers it after the swipe":  {before: keyguard(true, false, true), after: map[string]string{"swipe": keyguard(true, true, true)}, steps: 2, status: http.StatusBadGateway},
		"no answer":                         {steps: 1, status: http.StatusBadGateway},
		"unknown format":                    {before: unknown, steps: 1, status: http.StatusBadGateway},
		"unknown format after the swipe":    {before: keyguard(true, false, true), after: map[string]string{"swipe": unknown}, steps: 2, status: http.StatusBadGateway},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			served := servePhone(t, "")
			served.phone.Keyguard(test.before)
			for command, dump := range test.after {
				served.phone.KeyguardAfter(command, dump)
			}
			served.unlock(t, test.status, map[string]any{"pin": secret})
			if got, want := served.phone.Inputs(), unlockSteps[:test.steps]; !slices.Equal(got, want) {
				t.Fatalf("the phone received %q, want %q", got, want)
			}
			outcome := core.Succeeded
			if test.status != http.StatusNoContent {
				outcome = core.Failed
			}
			wantAudit(t, served.fixture, "adb.unlock", outcome)
		})
	}
}

func TestUnlockSaysWhetherThePhoneIsOpen(t *testing.T) {
	t.Parallel()
	open, locked, covered := keyguard(false, false, false), keyguard(true, false, true), keyguard(true, true, true)
	for name, test := range map[string]struct {
		later  map[int]string
		status int
		kind   string
	}{
		"right PIN":              {later: map[int]string{1: open}, status: http.StatusNoContent},
		"slow phone":             {later: map[int]string{4: open}, status: http.StatusNoContent},
		"opens behind an app":    {later: map[int]string{1: covered, 3: open}, status: http.StatusNoContent},
		"wrong PIN":              {status: http.StatusConflict, kind: stillLocked},
		"covered by an app":      {later: map[int]string{1: covered}, status: http.StatusBadGateway, kind: lockUnknown},
		"cannot be read anymore": {later: map[int]string{2: "WINDOW MANAGER POLICY STATE"}, status: http.StatusBadGateway, kind: lockUnknown},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			served := servePhone(t, "")
			served.phone.Keyguard(locked)
			for second, dump := range test.later {
				served.phone.KeyguardAfterPIN(second, dump)
			}
			response := served.Post("/devices/phone/adb/unlock", map[string]any{"pin": secret})
			coretest.WantStatus(t, response.Code, test.status)
			served.wantSecretHidden(t, response.Body.String())
			if test.kind != "" {
				wantProblem(t, response, test.kind)
			}
			if got := served.phone.Inputs(); !slices.Equal(got, unlockSteps) {
				t.Fatalf("the phone received %q, a PIN is typed once", got)
			}
		})
	}
}

func TestUnlockStopsWhenTheLockScreenCannotBeRead(t *testing.T) {
	t.Parallel()
	test := servePhone(t, "")
	test.phone.Keyguard(keyguard(true, false, true))
	test.phone.FailKeyguard()
	test.unlock(t, http.StatusBadGateway, map[string]any{"pin": secret})
	if got, want := test.phone.Inputs(), unlockSteps[:1]; !slices.Equal(got, want) {
		t.Fatalf("the phone received %q, want %q", got, want)
	}
}

func TestThePINStaysHiddenWhenUnlockingFails(t *testing.T) {
	t.Parallel()
	t.Run("the phone repeats its input", func(t *testing.T) {
		t.Parallel()
		test := servePhone(t, "")
		test.phone.FailInput("rejected " + secret)
		test.unlock(t, http.StatusBadGateway, map[string]any{"pin": secret})
		wantAudit(t, test.fixture, "adb.unlock", core.Failed)
	})
	t.Run("adb is missing", func(t *testing.T) {
		t.Parallel()
		test := servePhone(t, t.TempDir()+"/adb")
		test.unlock(t, http.StatusInternalServerError, map[string]any{"pin": secret})
		wantAudit(t, test.fixture, "adb.unlock", core.Failed)
	})
}

func TestARejectedPINIsNotRepeated(t *testing.T) {
	t.Parallel()
	test := servePhone(t, "")
	for name, body := range map[string]string{
		"symbols":           `{"pin":"` + secret + `!"}`,
		"shell characters":  `{"pin":"` + secret + `; reboot"}`,
		"a second line":     `{"pin":"` + secret + `\nreboot"}`,
		"too long":          `{"pin":"` + strings.Repeat(secret, 9) + `"}`,
		"a number":          `{"pin":` + secret + `}`,
		"a list":            `{"pin":["` + secret + `"]}`,
		"a misspelled name": `{"pim":"` + secret + `"}`,
		"an extra field":    `{"pin":"4821","` + secret + `":"` + secret + `"}`,
		"a repeated field":  `{"pin":` + secret + `,"pin":"` + secret + `"}`,
		"broken JSON":       `{"pin":"` + secret + `"`,
		"bare text":         secret,
		"too large":         `{"pin":"` + secret + `"}` + strings.Repeat(" ", secretBodyLimit),
	} {
		t.Run(name, func(t *testing.T) {
			test.unlock(t, http.StatusUnprocessableEntity, "Content-Type: application/json", strings.NewReader(body))
		})
	}
	test.unlock(t, http.StatusUnprocessableEntity, "Content-Type: text/plain", strings.NewReader(`{"pin":"`+secret+`"}`))
	test.unlock(t, http.StatusUnprocessableEntity)
	test.unlock(t, http.StatusUnprocessableEntity, map[string]any{"pin": "123"})
	if calls := test.phone.Calls(); len(calls) != 0 {
		t.Fatalf("adb ran %q", calls)
	}
}

func TestUnlockingFinishesWhenTheCallerLeavesAndNeverOverlaps(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		var mutex sync.Mutex
		var steps []string
		note := func(step string) {
			mutex.Lock()
			defer mutex.Unlock()
			steps = append(steps, step)
		}
		node := listing(inState("device"))
		node.run = func(ctx context.Context, request nodelink.ADBRun) (nodelink.ADBResult, error) {
			note("start " + strings.TrimSpace(request.Input))
			select {
			case <-ctx.Done():
				return nodelink.ADBResult{}, ctx.Err()
			case <-time.After(5 * time.Second):
			}
			note("end " + strings.TrimSpace(request.Input))
			return nodelink.ADBResult{}, nil
		}
		service, _, _ := newService(map[string]*fakeNode{"server": node}, phone)
		unlock := func(ctx context.Context, pin string) error {
			input := &UnlockDeviceInput{PathInput: PathInput{DeviceID: phone.ID}}
			input.Body.PIN = pin
			_, err := service.unlock(ctx, input)
			return err
		}
		leaving, leave := context.WithCancel(t.Context())
		impatient, giveUp := context.WithTimeout(t.Context(), 3*time.Second)
		defer giveUp()
		var group sync.WaitGroup
		group.Go(func() {
			if err := unlock(leaving, "1111"); err != nil {
				t.Errorf("the first unlock failed: %v", err)
			}
		})
		until.StillAfter(time.Second)
		leave()
		group.Go(func() {
			if err := unlock(impatient, "2222"); err == nil {
				t.Error("the second unlock did not give up")
			}
		})
		until.StillAfter(time.Second)
		group.Go(func() {
			if err := unlock(t.Context(), "3333"); err != nil {
				t.Errorf("the third unlock failed: %v", err)
			}
		})
		group.Wait()
		if want := []string{"start 1111", "end 1111", "start 3333", "end 3333"}; !slices.Equal(steps, want) {
			t.Fatalf("steps = %q, want %q", steps, want)
		}
	})
}
