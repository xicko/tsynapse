package lookout

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

var (
	patience          = DefaultPace.Patience
	patienceAfterStop = DefaultPace.AfterStop
	lookEvery         = DefaultPace.Look
)

const (
	testAccess = "access-secret"
	phoneOne   = "nPHONE1CNTRL"
	phoneTwo   = "nPHONE2CNTRL"
)

type google struct {
	mutex   sync.Mutex
	answers []int
	taken   []sentMessage
	paths   []string
	bearers []string
	asked   int
}

func (g *google) RoundTrip(request *http.Request) (*http.Response, error) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	var body sent
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		return nil, err
	}
	status := http.StatusOK
	if g.asked < len(g.answers) {
		status = g.answers[g.asked]
	}
	g.asked++
	if status == 0 {
		return nil, errors.New("there is no network")
	}
	if status == http.StatusOK {
		g.taken = append(g.taken, body.Message)
		g.paths = append(g.paths, request.URL.String())
		g.bearers = append(g.bearers, request.Header.Get("Authorization"))
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("{}")), Request: request}, nil
}

func (g *google) told() []string {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	var tokens []string
	for _, message := range g.taken {
		tokens = append(tokens, message.Token)
	}
	return tokens
}

type watched struct {
	*Keeper
	google  google
	answers atomic.Bool
	isAlone atomic.Bool
	slept   atomic.Int64
	logs    bytes.Buffer

	hubMutex sync.Mutex
	reported []nodelink.LookoutTold
	refusal  error
}

func (w *watched) refuseWith(refusal error) {
	w.hubMutex.Lock()
	defer w.hubMutex.Unlock()
	w.refusal = refusal
}

func (w *watched) Call(_ context.Context, method string, parameters, _ any) error {
	if method != nodelink.MethodLookoutTold {
		return errors.New("the hub does not know " + method)
	}
	w.hubMutex.Lock()
	defer w.hubMutex.Unlock()
	if w.refusal != nil {
		return w.refusal
	}
	w.reported = append(w.reported, parameters.(nodelink.LookoutTold))
	return nil
}

func watch(t *testing.T, use func(t *testing.T, w *watched)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		w := &watched{}
		w.Keeper = New(Surroundings{
			AskHub: func(context.Context) error {
				if w.answers.Load() {
					return nil
				}
				return errors.New("nobody answers")
			},
			Connected: func(context.Context) error {
				if w.isAlone.Load() {
					return errors.New("tailscale does not run")
				}
				return nil
			},
		}, DefaultPace, slog.New(slog.NewJSONHandler(&w.logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
		w.client.Transport = &w.google
		w.wall = func() time.Time { return clock.Now().Add(time.Duration(w.slept.Load())) }
		ctx, stop := context.WithCancel(t.Context())
		finished := make(chan struct{})
		go func() {
			defer close(finished)
			w.Run(ctx)
		}()
		w.Linked()
		use(t, w)
		stop()
		<-finished
		if text := w.logs.String(); strings.Contains(text, testAccess) || strings.Contains(text, "address-of-") {
			t.Errorf("a secret is in the log: %s", text)
		}
	})
}

func order(phones ...string) nodelink.Lookout {
	made := nodelink.Lookout{Project: "example-project", Access: testAccess, LastsSeconds: 3600}
	for _, phone := range phones {
		made.Phones = append(made.Phones, nodelink.LookoutPhone{DeviceID: phone, Address: nodelink.Secret("address-of-" + phone)})
	}
	return made
}

func (w *watched) give(t *testing.T, order nodelink.Lookout) error {
	t.Helper()
	body, err := json.Marshal(order)
	if err != nil {
		t.Fatal(err)
	}
	_, err = w.Take(t.Context(), body, nil)
	return err
}

func (w *watched) take(t *testing.T, phones ...string) {
	t.Helper()
	if err := w.give(t, order(phones...)); err != nil {
		t.Fatal(err)
	}
}

func (w *watched) wantTold(t *testing.T, phones ...string) {
	t.Helper()
	var want []string
	for _, phone := range phones {
		want = append(want, "address-of-"+phone)
	}
	if got := w.google.told(); !slices.Equal(got, want) {
		t.Fatalf("told %v, want %v", got, want)
	}
}

func TestPhonesHearOnceOfAHubThatIsAwayForFiveMinutes(t *testing.T) {
	watch(t, func(t *testing.T, w *watched) {
		w.take(t, phoneOne, phoneTwo)
		until.StillAfter(time.Hour / 2)
		w.wantTold(t)
		w.Unlinked()
		until.StillAfter(patience - time.Second)
		w.wantTold(t)
		until.StillAfter(lookEvery)
		w.wantTold(t, phoneOne, phoneTwo)
		until.StillAfter(3 * time.Hour)
		w.wantTold(t, phoneOne, phoneTwo)
		if w.held != nil {
			t.Error("the access is still held after use")
		}
		message := w.google.taken[0]
		if len(message.Data) != 1 || message.Data["hubAway"] != "true" || message.Android.Priority != "HIGH" {
			t.Errorf("sent %+v", message)
		}
		if w.google.paths[0] != "https://fcm.googleapis.com/v1/projects/example-project/messages:send" || w.google.bearers[0] != "Bearer "+testAccess {
			t.Errorf("sent to %s with %s", w.google.paths[0], w.google.bearers[0])
		}
	})
}

func TestAHubThatStopsByPlanHasMoreTime(t *testing.T) {
	watch(t, func(t *testing.T, w *watched) {
		w.take(t, phoneOne)
		if _, err := w.HubLeaves(t.Context(), nil, nil); err != nil {
			t.Fatal(err)
		}
		w.Unlinked()
		until.StillAfter(patienceAfterStop - time.Second)
		w.wantTold(t)
		until.StillAfter(lookEvery)
		w.wantTold(t, phoneOne)
	})
}

func TestAnUpdateOfTheHubRingsNobody(t *testing.T) {
	watch(t, func(t *testing.T, w *watched) {
		w.take(t, phoneOne)
		_, _ = w.HubLeaves(t.Context(), nil, nil)
		w.Unlinked()
		until.StillAfter(8 * time.Minute)
		w.Linked()
		until.StillAfter(time.Hour)
		w.wantTold(t)
		w.take(t, phoneOne)
		w.Unlinked()
		until.StillAfter(patience + lookEvery)
		w.wantTold(t, phoneOne)
	})
}

func TestOnlyASilentHubCounts(t *testing.T) {
	silences := map[string]func(w *watched, is bool){
		"the network of this computer is away": func(w *watched, is bool) { w.isAlone.Store(is) },
		"the hub answers without a link":       func(w *watched, is bool) { w.answers.Store(is) },
	}
	for name, excuse := range silences {
		t.Run(name, func(t *testing.T) {
			watch(t, func(t *testing.T, w *watched) {
				w.take(t, phoneOne)
				excuse(w, true)
				w.Unlinked()
				until.StillAfter(20 * time.Minute)
				w.wantTold(t)
				excuse(w, false)
				until.StillAfter(patience - lookEvery)
				w.wantTold(t)
				until.StillAfter(2 * lookEvery)
				w.wantTold(t, phoneOne)
			})
		})
	}
}

func TestSleepOfTheWatcherIsNoSilenceOfTheHub(t *testing.T) {
	watch(t, func(t *testing.T, w *watched) {
		w.take(t, phoneOne)
		w.Unlinked()
		until.StillAfter(4 * time.Minute)
		w.slept.Add(int64(30 * time.Minute))
		until.StillAfter(4 * time.Minute)
		w.wantTold(t)
		until.StillAfter(2 * time.Minute)
		w.wantTold(t, phoneOne)
	})
}

func TestTheAccessIsForgottenAfterItsHourAlsoWhenTheWatcherSlept(t *testing.T) {
	watch(t, func(t *testing.T, w *watched) {
		w.take(t, phoneOne)
		w.Unlinked()
		until.StillAfter(4 * time.Minute)
		w.slept.Add(int64(time.Hour))
		until.StillAfter(2 * patience)
		if w.google.asked != 0 || w.held != nil {
			t.Errorf("asked google %d times, still holds %v", w.google.asked, w.held != nil)
		}
	})
}

func TestTheWatcherTriesAgainUntilGoogleTakesIt(t *testing.T) {
	watch(t, func(t *testing.T, w *watched) {
		w.google.answers = []int{0, http.StatusServiceUnavailable, http.StatusTooManyRequests}
		w.take(t, phoneOne)
		w.Unlinked()
		until.StillAfter(patience + 4*lookEvery)
		w.wantTold(t, phoneOne)
	})
}

func TestAPhoneThatGoogleDoesNotKnowIsLeftOut(t *testing.T) {
	watch(t, func(t *testing.T, w *watched) {
		w.google.answers = []int{http.StatusNotFound}
		w.take(t, phoneOne, phoneTwo)
		w.Unlinked()
		until.StillAfter(time.Hour / 2)
		w.wantTold(t, phoneTwo)
		if w.google.asked != 2 {
			t.Errorf("asked google %d times", w.google.asked)
		}
	})
}

func TestAccessThatIsRefusedOrOverIsForgotten(t *testing.T) {
	watch(t, func(t *testing.T, w *watched) {
		w.google.answers = []int{http.StatusUnauthorized}
		w.take(t, phoneOne, phoneTwo)
		w.Unlinked()
		until.StillAfter(time.Hour / 2)
		if w.google.asked != 1 || w.held != nil {
			t.Errorf("asked google %d times, still holds %v", w.google.asked, w.held != nil)
		}
	})
	watch(t, func(t *testing.T, w *watched) {
		w.isAlone.Store(true)
		w.take(t, phoneOne)
		w.Unlinked()
		until.StillAfter(time.Hour + lookEvery)
		w.isAlone.Store(false)
		until.StillAfter(time.Hour)
		if w.google.asked != 0 || w.held != nil {
			t.Errorf("asked google %d times, still holds %v", w.google.asked, w.held != nil)
		}
	})
}

func TestNobodyWatchesWithoutAnOrderOrAfterItWasTakenBack(t *testing.T) {
	watch(t, func(t *testing.T, w *watched) {
		w.Unlinked()
		until.StillAfter(time.Hour)
		w.Linked()
		w.take(t, phoneOne)
		if err := w.give(t, nodelink.Lookout{}); err != nil {
			t.Fatal(err)
		}
		w.Unlinked()
		until.StillAfter(time.Hour)
		if w.google.asked != 0 || w.held != nil {
			t.Errorf("asked google %d times, still holds %v", w.google.asked, w.held != nil)
		}
	})
}

func TestTheHubHearsWhoWasToldAndHowLongItWasAway(t *testing.T) {
	watch(t, func(t *testing.T, w *watched) {
		w.take(t, phoneOne, phoneTwo)
		w.Unlinked()
		until.StillAfter(40 * time.Minute)
		linked, unlink := context.WithCancel(t.Context())
		w.Linked()
		w.refuseWith(errors.New("the database is away"))
		go func() { _ = w.Report(linked, w) }()
		until.StillAfter(time.Second)
		w.refuseWith(nil)
		until.StillAfter(2 * time.Minute)
		if len(w.reported) != 1 || w.reported[0].AwaySeconds != 40*60 || !slices.Equal(w.reported[0].DeviceIDs, []string{phoneOne, phoneTwo}) {
			t.Errorf("reported %+v", w.reported)
		}
		unlink()
	})
}

func TestAnOrderThatMakesNoSenseIsRefused(t *testing.T) {
	watch(t, func(t *testing.T, w *watched) {
		for name, change := range map[string]func(order *nodelink.Lookout){
			"another place": func(order *nodelink.Lookout) { order.Project = "../../elsewhere" },
			"too long":      func(order *nodelink.Lookout) { order.LastsSeconds = 3601 },
			"over":          func(order *nodelink.Lookout) { order.LastsSeconds = 0 },
			"no address":    func(order *nodelink.Lookout) { order.Phones[0].Address = "" },
		} {
			wrong := order(phoneOne)
			change(&wrong)
			if err := w.give(t, wrong); !nodelink.HasCode(err, nodelink.CodeInvalid) || w.held != nil {
				t.Errorf("%s: Take() = %v, holds %v", name, err, w.held != nil)
			}
		}
	})
}
