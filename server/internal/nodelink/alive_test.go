package nodelink

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/until"
)

const smallBuffer = 2

func TestOnlyAQuietLinkIsTested(t *testing.T) {
	withBuffers(t, smallBuffer, nil, func(t *testing.T, client *client) {
		tests := client.answerTests(0)
		until.StillAfter(testInterval / 4)
		for range 10 {
			until.StillAfter(testInterval / 2)
			client.send(frame{Kind: kindCancel, ID: "n1"})
		}
		if count := tests.Load(); count != 0 {
			t.Fatalf("a link that is in use was tested %d times", count)
		}
		until.StillAfter(3 * testInterval)
		if count := tests.Load(); count != 2 {
			t.Fatalf("a quiet link was tested %d times in three intervals, want 2", count)
		}
	})
}

func TestASlowLinkStaysOpen(t *testing.T) {
	withoutBuffers(t, nil, func(t *testing.T, client *client) {
		tests := client.answerTests(testTimeout - time.Second)
		until.StillAfter(time.Hour)
		select {
		case err := <-client.ended:
			t.Fatalf("the link ended with %v after %d tests", err, tests.Load())
		default:
		}
		if tests.Load() == 0 {
			t.Fatal("a quiet link was never tested")
		}
	})
}

func TestALargeFrameThatIsStillArrivingKeepsTheLink(t *testing.T) {
	received := make(chan int, 1)
	take := func(_ context.Context, body json.RawMessage, _ *Stream) (any, error) {
		received <- len(body)
		return struct{}{}, nil
	}
	withoutBuffers(t, map[string]Handler{MethodAgentEvents: take}, func(t *testing.T, client *client) {
		const parts, size = 40, 8 << 10
		message, err := client.connection.Writer(t.Context(), websocket.MessageText)
		if err != nil {
			t.Fatal(err)
		}
		pieces := []string{`{"kind":"request","id":"n1","method":"` + MethodAgentEvents + `","body":"`}
		for range parts {
			pieces = append(pieces, strings.Repeat("a", size))
		}
		for _, piece := range append(pieces, `"}`) {
			until.StillAfter(testInterval / 4)
			if _, err := io.WriteString(message, piece); err != nil {
				t.Fatalf("the link ended while a frame arrived: %v", err)
			}
		}
		if err := message.Close(); err != nil {
			t.Fatal(err)
		}
		if arrived := until.Received(t, received); arrived != parts*size+len(`""`) {
			t.Fatalf("received %d bytes", arrived)
		}
	})
}

func TestAQuietLinkStaysOpen(t *testing.T) {
	quick := func(context.Context, json.RawMessage, *Stream) (any, error) { return struct{}{}, nil }
	withBuffers(t, smallBuffer, nil, func(t *testing.T, client *client) {
		client.join(map[string]Handler{MethodWakeSend: quick})
		for range 3 {
			until.StillAfter(time.Hour)
			if err := client.peer.Call(t.Context(), MethodWakeSend, WakeSend{}, nil); err != nil {
				t.Fatalf("Call() = %v after an hour of silence", err)
			}
		}
	})
}

func TestASilentLinkEnds(t *testing.T) {
	withBuffers(t, smallBuffer, nil, func(t *testing.T, client *client) {
		until.StillAfter(testInterval / 2)
		client.send(frame{Kind: kindCancel, ID: "n1"})
		started := time.Now()
		client.wantEnd(errSilent)
		if waited := time.Since(started); waited < testInterval || waited > 2*testInterval+testTimeout {
			t.Fatalf("the link ended after %v of silence", waited)
		}
	})
}

type sleepyClock struct {
	slept atomic.Int64
}

func (c *sleepyClock) now() time.Time {
	return time.Now().Add(time.Duration(c.slept.Load()))
}

func (c *sleepyClock) sleep(duration time.Duration) {
	c.slept.Add(int64(duration))
}

func TestALinkThatDiedDuringSleepEndsAtOnce(t *testing.T) {
	clock := &sleepyClock{}
	withClock(t, clock.now, smallBuffer, nil, func(t *testing.T, client *client) {
		until.StillAfter(lookInterval + time.Second)
		client.send(frame{Kind: kindCancel, ID: "n1"})
		clock.sleep(time.Hour)
		started := time.Now()
		client.wantEnd(errSilent)
		if waited := time.Since(started); waited > lookInterval+wokenTimeout {
			t.Fatalf("the link ended %v after the computer woke up", waited)
		}
	})
}

func TestALinkThatLivesAfterSleepStays(t *testing.T) {
	clock := &sleepyClock{}
	withClock(t, clock.now, smallBuffer, nil, func(t *testing.T, client *client) {
		tests := client.answerTests(wokenTimeout - time.Second)
		until.StillAfter(time.Second)
		for range 3 {
			before := tests.Load()
			clock.sleep(time.Minute)
			until.StillAfter(lookInterval + wokenTimeout)
			if tests.Load() != before+1 {
				t.Fatal("the link was not tested once after the computer woke up")
			}
		}
		clock.sleep(-time.Hour)
		until.StillAfter(lookInterval)
		select {
		case err := <-client.ended:
			t.Fatalf("the link ended with %v", err)
		default:
		}
	})
}

func TestAQuietLinkIsNotTestedMoreOftenThanNeeded(t *testing.T) {
	withBuffers(t, smallBuffer, nil, func(t *testing.T, client *client) {
		tests := client.answerTests(0)
		until.StillAfter(time.Hour)
		if count := tests.Load(); count > int64(time.Hour/testInterval) || count < int64(time.Hour/(testInterval+2*lookInterval)) {
			t.Fatalf("a quiet link was tested %d times in an hour", count)
		}
	})
}
