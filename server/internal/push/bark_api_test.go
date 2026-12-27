package push

import (
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/webaddress"
)

const (
	barkPath  = "/devices/" + iPhone + "/bark"
	testsPath = "/devices/" + iPhone + "/push-tests?provider=bark"
)

func TestTheAddressThatBarkShowsIsSplit(t *testing.T) {
	t.Parallel()
	const key = fakeDeviceKey
	for text, want := range map[string]string{
		"https://api.day.app/" + key + "/":                    "https://api.day.app",
		" https://api.day.app/" + key + "/Title/Body?group=a": "https://api.day.app",
		"api.day.app/" + key:                                  "https://api.day.app",
		"http://bark.example.ts.net:8080/" + key:              "http://bark.example.ts.net:8080",
		"https://example.com/push/bark/" + key + "/%E6%8E%A8": "https://example.com/push/bark",
	} {
		if server, found, problem := splitBarkAddress(text); server != want || found != key || problem != "" {
			t.Errorf("%s is %q, %q, %q", text, server, found, problem)
		}
	}
	if server, found, _ := splitBarkAddress("https://bark.example.com/my-own_key"); server != "https://bark.example.com" || found != "my-own_key" {
		t.Errorf("a key that the owner chose is %q at %q", found, server)
	}
	for _, text := range []string{
		"", "https://api.day.app", "https://api.day.app/", "https://example.com/short/other", "ftp://api.day.app/" + key,
		"https://me:password@api.day.app/" + key, "http://127.0.0.1:8080/" + key, "http://localhost/" + key,
		"http://169.254.169.254/" + key, "http://[fe80::1]/" + key, "https://api.day.app/a%20b",
	} {
		if server, found, problem := splitBarkAddress(text); server != "" || found != "" || problem == "" || strings.Contains(problem, key) {
			t.Errorf("%s is taken as %q, %q, %q", text, server, found, problem)
		}
	}
}

func TestOnlyTheIPhoneItselfConnectsBark(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	own := coretest.Serve(t, running.Service, identity.Caller{DeviceID: iPhone})
	other := coretest.Serve(t, running.Service, coretest.Caller)
	read := func() Bark {
		t.Helper()
		answer := own.Get(barkPath)
		coretest.WantStatus(t, answer.Code, http.StatusOK)
		if strings.Contains(answer.Body.String(), fakeDeviceKey) {
			t.Fatalf("the secret address is given back: %s", answer.Body)
		}
		return coretest.Decode[Bark](t, answer.Body.Bytes())
	}
	if got := read(); got != (Bark{State: barkIsOff}) {
		t.Fatalf("before it is connected it is %+v", got)
	}
	address := map[string]any{"address": "https://bark.example.com/" + fakeDeviceKey + "/Hello"}
	mirrored := map[string]any{"mirrored": true}
	coretest.WantStatus(t, own.Patch(barkPath, mirrored).Code, http.StatusNotFound)
	coretest.WantStatus(t, other.Get(barkPath).Code, http.StatusForbidden)
	coretest.WantStatus(t, other.Put(barkPath, address).Code, http.StatusForbidden)
	coretest.WantStatus(t, other.Patch(barkPath, mirrored).Code, http.StatusForbidden)
	coretest.WantStatus(t, other.Delete(barkPath).Code, http.StatusForbidden)
	refused := own.Put(barkPath, map[string]any{"address": "ftp://example.com/" + fakeDeviceKey})
	if refused.Code != http.StatusUnprocessableEntity || strings.Contains(refused.Body.String(), fakeDeviceKey) {
		t.Fatalf("a wrong address is answered with %d %s", refused.Code, refused.Body)
	}

	coretest.WantStatus(t, own.Put(barkPath, address).Code, http.StatusOK)
	if got := read(); got != (Bark{State: barkIsNew, Server: "bark.example.com"}) {
		t.Fatalf("after it is connected it is %+v", got)
	}
	coretest.WantStatus(t, own.Patch(barkPath, mirrored).Code, http.StatusOK)
	coretest.WantStatus(t, own.Put(barkPath, address).Code, http.StatusOK)
	if got := read(); !got.Mirrored {
		t.Fatal("the switch for copies is lost with a new address")
	}
	coretest.WantStatus(t, own.Delete(barkPath).Code, http.StatusNoContent)
	if got := read(); got.State != barkIsOff {
		t.Fatalf("after it is taken away it is %+v", got)
	}
}

func TestAnIPhoneCanGetTheCopiesToo(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.connectBark(t)
	running.start(t)
	own := coretest.Serve(t, running.Service, identity.Caller{DeviceID: iPhone})
	coretest.WantStatus(t, own.Patch(barkPath, map[string]any{"mirrored": true}).Code, http.StatusOK)
	running.push(t, core.Message{Title: wording.AsIs("pixel: Chat"), Category: "notification", Key: "notification:1", GivesWay: true, Bundle: "n1/android/com.example.chat"})
	running.wantOnTheIPhone(t, "the copy", "pixel: Chat")
	if group := running.bark.sent()[0].Group; group != "pixel: Chat" {
		t.Errorf("an iPhone stacks it under %q", group)
	}
	running.Withdraw("notification:1")
	running.wantOnTheIPhone(t, "reading it elsewhere")
	running.finish(t)
}

func TestABroadcastReachesAHubThatHasOnlyBark(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.dependencies.Config.FCMCredentialsFile = ""
	api := coretest.Serve(t, running.Service, coretest.Caller)
	dinner := map[string]any{"title": "Dinner", "body": "Now"}
	coretest.WantStatus(t, api.Post("/broadcasts", dinner).Code, http.StatusServiceUnavailable)
	running.connectBark(t)
	running.start(t)
	coretest.WantStatus(t, api.Post("/broadcasts", dinner).Code, http.StatusAccepted)
	running.wantOnTheIPhone(t, "the broadcast", "Dinner")
	running.finish(t)
	if ways := running.Ways(t.Context()); len(ways) != 1 || ways[0].Name != "Bark" || ways[0].State != core.WayWorks {
		t.Fatalf("the hub says %+v", ways)
	}
}

func TestATestThroughBarkSaysWhatIsWrong(t *testing.T) {
	t.Parallel()
	for name, wanted := range map[string]struct {
		prepare func(*harness)
		status  int
		says    string
		state   string
	}{
		"it works":              {func(*harness) {}, http.StatusNoContent, "", barkWorks},
		"an unknown key":        {answersWith(unknownToBark(fakeDeviceKey)), http.StatusConflict, "copy the address again", barkForgot},
		"a removed app":         {answersWith(refusedByApple("Unregistered")), http.StatusConflict, "copy the address again", barkForgot},
		"a refusal of Apple":    {answersWith(refusedByApple("TopicDisallowed")), http.StatusBadGateway, "TopicDisallowed", barkFails},
		"text of the server":    {answersWith(refusedByApple("no " + fakeDeviceKey)), http.StatusBadGateway, "answered 500", barkFails},
		"another web page":      {answersWith(reply{status: http.StatusOK, body: "<html>" + fakeDeviceKey}), http.StatusConflict, "No Bark server", barkIsNew},
		"a page that is absent": {answersWith(reply{status: http.StatusNotFound}), http.StatusConflict, "No Bark server", barkIsNew},
		"a password":            {answersWith(reply{status: http.StatusTeapot, body: "I'm a teapot"}), http.StatusConflict, "password", barkFails},
		"too much to do":        {answersWith(reply{status: http.StatusTooManyRequests}), http.StatusServiceUnavailable, "in a minute", barkFails},
		"a server that is away": {func(running *harness) { running.bark.server.Close() }, http.StatusServiceUnavailable, "does not reach", barkFails},
		"an address inside":     {func(running *harness) { running.isRefused = webaddress.IsRefused }, http.StatusConflict, "never calls", barkFails},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			running := newHarness(t)
			running.connectBark(t)
			wanted.prepare(running)
			own := coretest.Serve(t, running.Service, identity.Caller{DeviceID: iPhone})
			coretest.WantStatus(t, own.Post(testsPath).Code, http.StatusServiceUnavailable)
			running.start(t)
			until.True(t, "the start", func() bool { return running.Service.bark.Load() != nil })
			answer := own.Post(testsPath)
			coretest.WantStatus(t, answer.Code, wanted.status)
			if text := answer.Body.String(); !strings.Contains(text, wanted.says) || strings.Contains(text, fakeDeviceKey) {
				t.Errorf("the answer is %s", text)
			}
			if got := coretest.Decode[Bark](t, own.Get(barkPath).Body.Bytes()); got.State != wanted.state {
				t.Errorf("the state is %+v, want %s", got, wanted.state)
			}
			running.push(t, core.Message{Title: wording.AsIs("title-secret"), Body: wording.AsIs("body-secret")})
			running.finish(t)
			if logged := running.logs.String(); strings.Contains(logged, "secret") {
				t.Errorf("logged a secret: %s", logged)
			}
		})
	}
}

func answersWith(said reply) func(*harness) {
	return func(running *harness) { running.bark.answer = func(barkMessage) reply { return said } }
}

func TestAnIPhoneThatBarkForgotIsAProblem(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.connectBark(t)
	running.bark.answer = func(sent barkMessage) reply { return unknownToBark(sent.DeviceKey) }
	if finding := running.looked(t)[barkOn(iPhone)]; finding.Level != 0 {
		t.Fatalf("before the first message it is %+v", finding)
	}
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("Milk")})
	until.True(t, "the problem", func() bool { return running.looked(t)[barkOn(iPhone)].Level == 1 })
	if finding := running.looked(t)[providerBark]; finding.Level != 0 {
		t.Errorf("the server itself works, and it is %+v", finding)
	}
	if title := running.looked(t)[barkOn(iPhone)].Title; title.String() != "The iPhone gets no push messages" || title.In(wording.Mongolian) != "iPhone утас push мэдэгдэл авахгүй байна" {
		t.Errorf("an iPhone without a name is called %q and %q", title, title.In(wording.Mongolian))
	}
	running.finish(t)
}
