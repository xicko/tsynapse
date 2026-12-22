//go:build unix

package adb

import (
	"context"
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

func TestUnlockTypesThePINWithoutShowingIt(t *testing.T) {
	t.Parallel()
	for name, keyguard := range map[string]string{
		"locked":              "  KeyguardServiceDelegate\n    showing=true\n    secure=true",
		"unknown dump format": "WINDOW MANAGER POLICY STATE",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			test := servePhone(t, "")
			test.phone.Keyguard(keyguard)
			test.unlock(t, http.StatusNoContent, map[string]any{"pin": secret})
			if got := test.phone.Inputs(); !slices.Equal(got, unlockSteps) {
				t.Fatalf("the phone received %q, want %q", got, unlockSteps)
			}
			wantAudit(t, test.fixture, "adb.unlock", core.Succeeded)
		})
	}
}

func TestUnlockDoesNotTypeThePINIntoAnUnlockedPhone(t *testing.T) {
	t.Parallel()
	test := servePhone(t, "")
	test.phone.Keyguard("  KeyguardServiceDelegate\n    showing=false\n    secure=true")
	test.unlock(t, http.StatusNoContent, map[string]any{"pin": secret})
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
		"too large":         `{"pin":"` + secret + `"}` + strings.Repeat(" ", pinBodyLimit),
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
		time.Sleep(time.Second)
		leave()
		group.Go(func() {
			if err := unlock(impatient, "2222"); err == nil {
				t.Error("the second unlock did not give up")
			}
		})
		time.Sleep(time.Second)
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
