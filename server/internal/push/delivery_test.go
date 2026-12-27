package push

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestFCMMessageCarriesWhatTheAppNeeds(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.register(t, map[string]string{"n1": "phone"})
	data := map[string]string{"fileId": "f1", categoryKey: "forged"}
	running.push(t, core.Message{Title: wording.AsIs("New file"), Body: wording.AsIs("a.txt"), Category: "files", Data: data})
	data["fileId"] = "changed"
	happened := time.Now().Add(-time.Minute)
	running.push(t, core.Message{
		Title: wording.AsIs("Offline"), Category: "devices", Urgent: true, Key: "device:n1", HappenedAt: happened, ExpiresAt: time.Now().Add(time.Hour),
	})
	running.start(t)
	running.finish(t)

	sent := running.fcm.sent()
	if len(sent) != 2 {
		t.Fatalf("sent %d messages", len(sent))
	}
	calm, urgent := sent[0], sent[1]
	if urgent.Android.Notification.Tag != "device:n1" || urgent.Apple.Headers["apns-collapse-id"] != shortKey("device:n1") {
		t.Errorf("the next message about this device would not replace %+v %+v", urgent.Android, urgent.Apple)
	}
	if shown := urgent.Android.Notification.EventTime; shown != happened.UTC().Format(time.RFC3339Nano) || calm.Android.Notification.EventTime != "" {
		t.Errorf("the messages say they happened at %q and %q", shown, calm.Android.Notification.EventTime)
	}
	wantLife(t, urgent, time.Hour)
	wantLife(t, calm, usefulFor)
	if calm.Data["fileId"] != "f1" || calm.Data[categoryKey] != "files" || len(calm.Data) != 2 {
		t.Errorf("data = %v", calm.Data)
	}
	if *calm.Notification != (fcmNotification{Title: "New file", Body: "a.txt"}) {
		t.Errorf("notification = %+v", calm.Notification)
	}
	if calm.Android.Priority != "NORMAL" || calm.Android.Notification.ChannelID != channelDefault || calm.Apple.Headers["apns-priority"] != "5" {
		t.Errorf("a calm message is sent as %+v %+v", calm.Android, calm.Apple)
	}
	if urgent.Android.Priority != "HIGH" || urgent.Android.Notification.ChannelID != channelUrgent || urgent.Apple.Headers["apns-priority"] != "10" {
		t.Errorf("an urgent message is sent as %+v %+v", urgent.Android, urgent.Apple)
	}
	if calm.Android.Notification.Tag == "" || calm.Android.Notification.Tag == urgent.Android.Notification.Tag {
		t.Error("two messages replace each other")
	}
	if !slices.Equal(running.fcm.bearers, []string{"Bearer " + fakeAccess, "Bearer " + fakeAccess}) {
		t.Errorf("authorized with %v", running.fcm.bearers)
	}
	if scopes := running.fcm.scopes(t); !slices.Equal(scopes, []string{fcmScope}) {
		t.Errorf("signed in for %v, want once for messaging", scopes)
	}
	if len(running.fcm.unknownPath) != 0 {
		t.Errorf("asked for %v", running.fcm.unknownPath)
	}
}

func TestEachKindOfMessageHasItsChannel(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		message  core.Message
		channel  string
		priority string
		sound    bool
	}{
		"normal":           {core.Message{}, "default", "NORMAL", false},
		"quiet":            {core.Message{Quiet: true}, "quiet", "NORMAL", false},
		"urgent":           {core.Message{Urgent: true}, "urgent", "HIGH", true},
		"urgent and quiet": {core.Message{Urgent: true, Quiet: true}, "urgent", "HIGH", true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			made := newFCMMessage("phone", message{Message: test.message}, time.Now())
			if made.Android.Notification.ChannelID != test.channel || made.Android.Priority != test.priority || (made.Apple.Payload != nil) != test.sound {
				t.Errorf("sent as %+v %+v", made.Android, made.Apple)
			}
		})
	}
}

func wantLife(t *testing.T, sent fcmMessage, want time.Duration) {
	t.Helper()
	life, err := time.ParseDuration(sent.Android.TimeToLive)
	if err != nil || life > want || life < want-time.Minute {
		t.Errorf("Google keeps the message for %q, want %v", sent.Android.TimeToLive, want)
	}
	seconds, err := strconv.ParseInt(sent.Apple.Headers["apns-expiration"], 10, 64)
	if left := time.Until(time.Unix(seconds, 0)); err != nil || left > want || left < want-time.Minute {
		t.Errorf("Apple keeps the message for %v, want %v", left, want)
	}
}

func TestNtfyMessage(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.dependencies.Config.FCMCredentialsFile = ""
	running.useNtfy()
	running.push(t, core.Message{Title: wording.AsIs("Zoë\nlaptop"), Body: wording.AsIs("is \"offline\""), Urgent: true})
	running.dependencies.Config.Listen = "tailscale:7420"
	running.dependencies.Tailnet = &coretest.Tailnet{Value: thisHub(true)}
	running.push(t, core.Message{Title: wording.AsIs("File"), Body: wording.AsIs("a.txt"), Category: "files", Data: map[string]string{"fileId": "f1"}})
	running.push(t, core.Message{Title: wording.AsIs("Summary"), Quiet: true, Key: "catch-up:n1"})
	running.start(t)
	running.finish(t)

	sent := running.ntfy.sent()
	if len(sent) != 3 {
		t.Fatalf("sent %d messages", len(sent))
	}
	if sent[0].Topic != fakeTopic || sent[0].Title != "Zoë\nlaptop" || sent[0].Message != "is \"offline\"" || sent[0].Priority != 5 {
		t.Errorf("urgent message %+v", sent[0])
	}
	if sent[0].Click != "" || sent[1].Click != "http://hub.example.ts.net:7420/storage?open=f1" {
		t.Errorf("a tap opens %q and %q", sent[0].Click, sent[1].Click)
	}
	if sent[1].Priority != 3 || len(sent[1].Tags) != 0 {
		t.Errorf("calm message %+v", sent[1])
	}
	if sent[2].Priority != 2 || sent[2].SequenceID != shortKey("catch-up:n1") || sent[1].SequenceID == sent[0].SequenceID {
		t.Errorf("quiet message %+v after %+v", sent[2], sent[1])
	}
	request := running.ntfy.requests[0]
	if request.Header.Get("Authorization") != "Bearer ntfy-secret" || strings.Contains(request.URL.String(), fakeTopic) {
		t.Errorf("sent to %s with %v", request.URL, request.Header)
	}
	if len(running.fcm.sent()) != 0 {
		t.Error("FCM was used without credentials")
	}
}

func TestTheSendingDeviceAndRemovedDevicesAreLeftOut(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.register(t, map[string]string{"n1": "sender", "n2": "phone", "n3": "lost", "n4": "tablet", "n5": "shows it"})
	for deviceID, removedAt := range map[string]any{"n3": time.Now(), "n4": nil} {
		_, err := running.dependencies.Database.Exec(t.Context(),
			"INSERT INTO devices (id, name, hostname, os, addresses, online, removed_at) VALUES ($1, 'd', 'd', 'android', '{}', false, $2)",
			deviceID, removedAt)
		if err != nil {
			t.Fatal(err)
		}
	}
	running.push(t, core.Message{Title: wording.AsIs("Hello"), ExcludeDeviceID: "n1", AlreadyShownOn: []string{"n1", "n5"}})
	running.start(t)
	running.finish(t)
	wantTokens(t, running.fcm.tokens(), "phone", "tablet")
}

func TestATemporaryFailureIsRetried(t *testing.T) {
	t.Parallel()
	for name, failed := range map[string]reply{
		"unavailable": {status: http.StatusServiceUnavailable},
		"internal":    {status: http.StatusInternalServerError, body: "<html>"},
		"quota":       {status: http.StatusTooManyRequests, retryAfter: "0"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			running := newHarness(t)
			running.useNtfy()
			running.register(t, map[string]string{"n1": "phone"})
			delivered := reply{status: http.StatusOK}
			running.fcm.answer = func(_ fcmMessage, attempt int) reply {
				if attempt < 3 {
					return failed
				}
				return delivered
			}
			running.ntfy.answer = func(attempt int) reply {
				if attempt < 2 {
					return failed
				}
				return delivered
			}
			running.start(t)
			running.push(t, core.Message{Title: wording.AsIs("Hello")})
			until.True(t, "the third attempt", func() bool { return len(running.fcm.sent()) == 3 })
			running.finish(t)

			sent := running.fcm.sent()
			if len(sent) != 3 || len(running.ntfy.sent()) != 2 {
				t.Fatalf("FCM was tried %d times and ntfy %d times", len(sent), len(running.ntfy.sent()))
			}
			if sent[0].Android.Notification.Tag != sent[2].Android.Notification.Tag {
				t.Error("a retry would show a second notification")
			}
			if logged := running.logs.String(); logged != "" {
				t.Errorf("logged %s", logged)
			}
		})
	}
}

func TestRetryAfterIsHonoured(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.register(t, map[string]string{"n1": "phone"})
	times := make(chan time.Time, 2)
	running.fcm.answer = func(_ fcmMessage, attempt int) reply {
		times <- time.Now()
		if attempt == 1 {
			return reply{status: http.StatusTooManyRequests, retryAfter: "1"}
		}
		return reply{status: http.StatusOK}
	}
	running.start(t)
	running.push(t, core.Message{Title: "Hello"})
	first, second := until.Received(t, times), until.Received(t, times)
	if waited := second.Sub(first); waited < time.Second {
		t.Fatalf("tried again after %v", waited)
	}
	running.finish(t)
}

func TestAMessageThatCannotArriveIsDropped(t *testing.T) {
	t.Parallel()
	for name, answer := range map[string]reply{
		"never accepted": refusal(http.StatusBadRequest, "INVALID_ARGUMENT"),
		"wrong sender":   refusal(http.StatusForbidden, "SENDER_ID_MISMATCH"),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			running := newHarness(t)
			running.register(t, map[string]string{"n1": "phone"})
			running.fcm.answer = func(sent fcmMessage, _ int) reply {
				if sent.Data[categoryKey] == "bad" {
					return answer
				}
				return reply{status: http.StatusOK}
			}
			running.push(t, core.Message{Title: wording.AsIs("Bad"), Category: "bad"})
			running.push(t, core.Message{Title: wording.AsIs("Good"), Category: "good"})
			running.start(t)
			running.finish(t)

			sent := running.fcm.sent()
			if len(sent) != 2 || sent[1].Data[categoryKey] != "good" {
				t.Fatalf("%d requests, want one for the bad message and then the good one", len(sent))
			}
			if logged := running.logs.String(); strings.Count(logged, "dropped a push message") != 1 || !strings.Contains(logged, `"category":"bad"`) {
				t.Fatalf("logged %s", logged)
			}
			if got := registered(t, running.Service); got["n1"] != "phone" {
				t.Fatal("the token was removed")
			}
		})
	}
}

func TestAnUnregisteredTokenIsDeleted(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.register(t, map[string]string{"n1": "expired", "n2": "phone", "n3": "replaced", "n4": "misrouted"})
	running.fcm.answer = func(sent fcmMessage, _ int) reply {
		switch sent.Token {
		case "replaced":
			if err := running.saveToken(context.Background(), notificationToken("n3", "renewed")); err != nil {
				t.Error(err)
			}
			return refusal(http.StatusNotFound, fcmUnregistered)
		case "expired":
			return refusal(http.StatusNotFound, fcmUnregistered)
		case "misrouted":
			return refusal(http.StatusNotFound, "")
		default:
			return reply{status: http.StatusOK}
		}
	}
	running.push(t, core.Message{Title: wording.AsIs("Hello")})
	running.start(t)
	running.finish(t)

	wantTokens(t, running.fcm.tokens(), "expired", "misrouted", "phone", "renewed", "replaced")
	stored := registered(t, running.Service)
	if _, found := stored["n1"]; found || stored["n2"] != "phone" || stored["n3"] != "renewed" || stored["n4"] != "misrouted" {
		t.Fatalf("stored %v", stored)
	}
	logged := running.logs.String()
	if strings.Count(logged, "forgot an expired push token") != 1 || strings.Count(logged, "dropped a push message") != 2 ||
		strings.Count(logged, "fcm answered 404 UNREGISTERED") != 1 {
		t.Fatalf("logged %s", logged)
	}
}

func TestOneSlowTargetHoldsUpNobodyElse(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.useNtfy()
	running.register(t, map[string]string{"n1": "stuck", "n2": "phone"})
	blocked := make(chan struct{})
	release := sync.OnceFunc(func() { close(blocked) })
	t.Cleanup(release)
	running.ntfy.answer = func(int) reply { <-blocked; return reply{status: http.StatusOK} }
	running.fcm.answer = func(sent fcmMessage, _ int) reply {
		if sent.Token == "stuck" {
			<-blocked
		}
		return reply{status: http.StatusOK}
	}
	running.start(t)
	for number := range 20 {
		running.push(t, core.Message{Title: wording.AsIs(strconv.Itoa(number))})
	}
	reached := func(token string) int {
		count := 0
		for _, sent := range running.fcm.tokens() {
			if sent == token {
				count++
			}
		}
		return count
	}
	until.True(t, "delivery to the free device", func() bool { return reached("phone") == 20 })
	release()
	running.finish(t)
	if reached("stuck") != 20 || len(running.ntfy.sent()) != 20 {
		t.Fatalf("the slow targets got %d and %d messages", reached("stuck"), len(running.ntfy.sent()))
	}
}

func TestMessagesKeepTheirOrderThroughARetry(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.register(t, map[string]string{"n1": "phone"})
	delivered := make(chan string, 10)
	running.fcm.answer = func(sent fcmMessage, attempt int) reply {
		if attempt == 1 {
			return reply{status: http.StatusServiceUnavailable}
		}
		delivered <- sent.Notification.Title
		return reply{status: http.StatusOK}
	}
	running.start(t)
	for number := range cap(delivered) {
		running.push(t, core.Message{Title: wording.AsIs(strconv.Itoa(number))})
	}
	running.finish(t)
	for number := range cap(delivered) {
		if title := until.Received(t, delivered); title != strconv.Itoa(number) {
			t.Fatalf("message %s arrived in place %d", title, number)
		}
	}
}

func TestOnlyTheNewestStateIsSentAfterAnOutage(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.register(t, map[string]string{"n1": "phone"})
	var away atomic.Bool
	away.Store(true)
	arrived := make(chan string, 4)
	running.fcm.answer = func(sent fcmMessage, _ int) reply {
		if away.Load() {
			return reply{status: http.StatusServiceUnavailable}
		}
		arrived <- sent.Notification.Title
		return reply{status: http.StatusOK}
	}
	running.start(t)
	for _, state := range []string{"offline", "online", "offline again", "online again"} {
		running.push(t, core.Message{Title: wording.AsIs(state), Key: "device:n2"})
		until.True(t, "an attempt with the state "+state, func() bool {
			sent := running.fcm.sent()
			return len(sent) > 0 && sent[len(sent)-1].Notification.Title == state
		})
	}
	away.Store(false)
	running.finish(t)
	if len(arrived) != 1 || until.Received(t, arrived) != "online again" {
		t.Fatal("the phone does not show the newest state alone")
	}
}
