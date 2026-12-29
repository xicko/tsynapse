//go:build unix

package adb

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	wakes = "[keyevent][KEYCODE_WAKEUP]"
	shop  = "com.example.shop"
)

var (
	unlocked = keyguard(false, false, false)
	secured  = keyguard(true, false, true)
)

func TestTheStepsOfAnAgentReachThePhone(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		touches []core.PhoneTouch
		want    []string
	}{
		"a tap":       {[]core.PhoneTouch{{Kind: "tap", X: 540, Y: 2100}}, []string{"[tap][540][2100]"}},
		"a long one":  {[]core.PhoneTouch{{Kind: "swipe", X: 5, Y: 6, ToX: 5, ToY: 6, Milliseconds: 1000}}, []string{"[swipe][5][6][5][6][1000]"}},
		"a key":       {[]core.PhoneTouch{{Kind: "key", Key: "BACK"}}, []string{"[keyevent][KEYCODE_BACK]"}},
		"a text":      {[]core.PhoneTouch{{Kind: "text", Text: `it's $(reboot) "x"; reboot`}, {Kind: "key", Key: "ENTER"}}, []string{`[text][it's $(reboot) "x"; reboot]`, "[keyevent][KEYCODE_ENTER]"}},
		"three lines": {[]core.PhoneTouch{{Kind: "text", Text: "one\ntwo"}}, []string{"[text][one]", "[keyevent][KEYCODE_ENTER]", "[text][two]"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			served := servePhone(t, "")
			served.phone.Keyguard(unlocked)
			if err := served.service.TouchForAgent(t.Context(), phone.ID, test.touches...); err != nil {
				t.Fatal(err)
			}
			if got, want := served.phone.Inputs(), append([]string{wakes}, test.want...); !slices.Equal(got, want) {
				t.Fatalf("the phone got %q, want %q", got, want)
			}
			for _, touch := range test.touches {
				if len(touch.Text) > 3 && strings.Contains(strings.Join(served.phone.Calls(), "\n"), touch.Text) {
					t.Fatal("the text is in the arguments of adb")
				}
			}
		})
	}
}

func TestALockedPhoneIsNotTouched(t *testing.T) {
	t.Parallel()
	served := servePhone(t, "")
	served.phone.Keyguard(secured)
	for name, act := range map[string]func(ctx context.Context) error{
		"wake": func(ctx context.Context) error { return served.service.WakeForAgent(ctx, phone.ID) },
		"touch": func(ctx context.Context) error {
			return served.service.TouchForAgent(ctx, phone.ID, core.PhoneTouch{Kind: "tap"})
		},
		"open": func(ctx context.Context) error { return served.service.OpenForAgent(ctx, phone.ID, shop) },
	} {
		if err := act(t.Context()); !core.HasProblem(err, stillLocked) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if got := served.phone.Inputs(); !slices.Equal(got, []string{wakes, wakes, wakes}) || len(served.phone.Started()) != 0 {
		t.Fatalf("a locked phone got %q and %q", got, served.phone.Started())
	}
	served.phone.KeyguardAfter("dismiss", unlocked)
	if err := served.service.TouchForAgent(t.Context(), phone.ID, core.PhoneTouch{Kind: "tap"}); err != nil {
		t.Fatalf("a phone without a PIN stays locked: %v", err)
	}
}

func TestAnAgentOpensAnAppAndReadsItsLog(t *testing.T) {
	t.Parallel()
	served := servePhone(t, "")
	served.phone.Keyguard(unlocked)
	served.phone.Install([]string{"  " + shop + "/.MainActivity"}, []string{"package:" + shop}, nil)
	served.phone.Log("one", "two", "three")
	if err := served.service.OpenForAgent(t.Context(), phone.ID, shop); err != nil {
		t.Fatal(err)
	}
	lines, err := served.service.LogForAgent(t.Context(), phone.ID, shop, 2)
	if err != nil || lines != "two\nthree\n" {
		t.Fatalf("the log = %q, %v", lines, err)
	}
	want := []string{"am start -n " + shop + "/.MainActivity", "logcat -d -v time --uid=10123"}
	if got := served.phone.Started(); !slices.Equal(got, want) {
		t.Fatalf("the phone started %q, want %q", got, want)
	}
	if err := served.service.OpenForAgent(t.Context(), phone.ID, "com.example.other"); err == nil {
		t.Error("an app that is not there was opened")
	}
	if _, err := served.service.LogForAgent(t.Context(), phone.ID, "com.example.other", 2); err == nil {
		t.Error("an app that is not there has a log")
	}
}

func TestAnAgentSeesTheScreen(t *testing.T) {
	t.Parallel()
	served := servePhone(t, "")
	served.phone.Screen(1080, 2400)
	served.phone.Tree(1080, 2400, `<node window-type="1" package="`+shop+`" class="android.widget.Button" text="Save" clickable="true" enabled="true" visible-to-user="true" bounds="[0,0][100,100]"/>`)
	seen, err := served.service.LookForAgent(t.Context(), phone.ID)
	if err != nil || seen.App != shop || seen.Height != 1200 || len(seen.Elements) != 1 {
		t.Fatalf("look = %+v, %v", seen, err)
	}
}

func TestAnAgentGetsNoPhoneOnAPortThatWasOnlyTried(t *testing.T) {
	t.Parallel()
	served := servePhone(t, "")
	guessed := phone
	guessed.ADBGuessed = true
	served.fixture.Devices.Items = []core.Device{guessed}
	if err := served.service.WakeForAgent(t.Context(), phone.ID); !core.HasProblem(err, unconfirmed) {
		t.Errorf("wake: %v", err)
	}
	if _, err := served.service.LookForAgent(t.Context(), phone.ID); !core.HasProblem(err, unconfirmed) {
		t.Errorf("look: %v", err)
	}
	if slices.ContainsFunc(served.phone.Calls(), func(call string) bool { return call != "devices -l" }) {
		t.Fatalf("adb ran %q", served.phone.Calls())
	}
}

func TestAnAgentNeverMakesThePhoneAskForAComputer(t *testing.T) {
	t.Parallel()
	service, _, nodes := newService(map[string]*fakeNode{
		"allowed": listing().connectsAs(stateReady),
		"new":     listing().connectsAs(stateUnauthorized),
	}, phone)
	service.learn(t.Context(), phone.ID, "allowed", stateReady)
	if err := service.WakeForAgent(t.Context(), phone.ID); err != nil {
		t.Fatalf("the allowed computer: %v", err)
	}
	nodes.unlink("allowed")
	nodes.forget()
	if err := service.WakeForAgent(t.Context(), phone.ID); !core.HasProblem(err, notAllowed) || !strings.Contains(err.Error(), "allows none") {
		t.Fatalf("without the allowed computer: %v", err)
	}
	if got := nodes.calls(); len(got) != 0 {
		t.Fatalf("calls = %q, an agent must not make the phone ask", got)
	}
}

func TestAnOlderNodeSaysThatItNeedsAnUpdate(t *testing.T) {
	t.Parallel()
	service, _, nodes := newService(map[string]*fakeNode{"a": listing(inState(stateReady))}, phone)
	service.dependencies.Nodes = olderNodes{nodes}
	if _, err := service.LookForAgent(t.Context(), phone.ID); !core.HasProblem(err, olderNode) || !strings.Contains(err.Error(), "too old to") {
		t.Fatalf("error = %v", err)
	}
}

type olderNodes struct {
	*fakeNodes
}

func (o olderNodes) Call(ctx context.Context, nodeID, method string, parameters, result any) error {
	if method == nodelink.MethodADBLook {
		return nodelink.Errorf(nodelink.CodeUnknownMethod, "the method is not known")
	}
	return o.fakeNodes.Call(ctx, nodeID, method, parameters, result)
}
