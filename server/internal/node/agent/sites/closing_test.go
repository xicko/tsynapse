package sites

import (
	"context"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/clock"
)

func TestADoorClosesByItself(t *testing.T) {
	t.Parallel()
	b := newBench(t, http.NotFoundHandler())
	b.keeper.idle = 50 * time.Millisecond
	address := b.open(b.wish())
	until.True(t, "the door closes", func() bool { return len(b.keeper.OpenPorts("one", phone)) == 0 })
	until.True(t, "nobody listens", func() bool {
		connection, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", strings.TrimPrefix(originOf(t, address), "http://"))
		if err != nil {
			return true
		}
		_ = connection.Close()
		return false
	})
}

func TestAForgottenTabKeepsNoDoorOpen(t *testing.T) {
	t.Parallel()
	b := newBench(t, http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Upgrade") == "" {
			return
		}
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			return
		}
		defer func() { _ = connection.CloseNow() }()
		for connection.Write(request.Context(), websocket.MessageText, []byte("still here")) == nil {
			<-time.After(20 * time.Millisecond)
		}
	}))
	b.keeper.idle = 500 * time.Millisecond
	address := b.open(b.wish())
	client, own := browser(t), originOf(t, address)
	ask(t, client, address)
	client.Timeout = 0
	connection, response, err := websocket.Dial(t.Context(), own+"/", &websocket.DialOptions{HTTPClient: client, HTTPHeader: http.Header{"Origin": {own}}})
	if response != nil && response.Body != nil {
		_ = response.Body.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	limited, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	for err == nil {
		_, _, err = connection.Read(limited)
	}
	if limited.Err() != nil || b.keeper.IsLookedAt("one", time.Hour) {
		t.Fatal("an open socket keeps the door open")
	}
}

func TestADoorClosesAtLastAlsoWhenItIsUsed(t *testing.T) {
	t.Parallel()
	b := newBench(t, http.NotFoundHandler())
	b.keeper.longest = 300 * time.Millisecond
	address, client := b.open(b.wish()), browser(t)
	until.True(t, "the door closes although a tab asks again and again", func() bool {
		response, _ := ask(t, client, address)
		return response == nil
	})
}

func TestTheTimeThatTheComputerSleepsCounts(t *testing.T) {
	t.Parallel()
	var slept atomic.Int64
	b := newBench(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	if now := b.keeper.clock().String(); strings.Contains(now, "m=") {
		t.Fatalf("%s has the clock that stands still during sleep", now)
	}
	b.keeper.clock = func() time.Time { return clock.Now().Add(time.Duration(slept.Load())) }
	address, client := b.open(b.wish()), browser(t)
	slept.Store(int64(closesAfter - time.Minute))
	if response, _ := ask(t, client, address); response == nil || response.StatusCode != http.StatusOK {
		t.Fatalf("after a short sleep the page answers %+v", response)
	}
	slept.Store(int64(2 * closesAfter))
	if response, _ := ask(t, client, address); response != nil || b.keeper.IsLookedAt("one", closesAfter) {
		t.Fatalf("after a long sleep the first request opens the door again: %+v", response)
	}
	if again := b.open(b.wish()); again != address {
		t.Fatalf("a press opens %s, and before the next look it was %s", again, address)
	}

	b.keeper.CloseSession("one")
	b.keeper.looks = 10 * time.Millisecond
	b.open(b.wish())
	slept.Add(int64(closesAfter))
	until.True(t, "the door is closed the next morning", func() bool { return len(b.keeper.OpenPorts("one", phone)) == 0 })
}
