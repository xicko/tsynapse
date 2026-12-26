package logins

import (
	"context"
	"fmt"
	"log/slog"
	"net/netip"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

func TestALineThatTheJournalTrimmedHasNoAddress(t *testing.T) {
	t.Parallel()
	const line = "Connection closed by invalid user x 100.64.0.7 port 33001"
	tests := map[string]struct {
		raw  string
		want source
	}{
		"as it was sent":        {want: source{address: netip.MustParseAddr("100.64.0.7"), isFew: true}},
		"without its last sign": {raw: `,"SYSLOG_RAW":"<38>Dec 26 12:00:00 sshd[7]: ` + line + ` "`, want: outside},
		"with odd signs":        {raw: `,"SYSLOG_RAW":[60,51,56,62,255]`, want: outside},
		"too long to be shown":  {raw: `,"SYSLOG_RAW":null`, want: outside},
	}
	for name, test := range tests {
		var told []source
		var asked []string
		found := newFailures(func(from source, _ time.Time) { told = append(told, from) })
		from := &journal{found: found, read: func(_ context.Context, arguments []string, each func(line []byte)) error {
			asked = arguments
			each(fmt.Appendf(nil, `{"__CURSOR":"c1","__REALTIME_TIMESTAMP":"1","MESSAGE":%q%s}`, line, test.raw))
			return nil
		}}
		if err := from.look(t.Context()); err != nil {
			t.Fatal(err)
		}
		found.forget(time.Unix(1000, 0))
		if !slices.Equal(told, []source{test.want}) {
			t.Errorf("%s: told %v, want %v", name, told, test.want)
		}
		if !slices.Contains(asked, "--output-fields=MESSAGE,SYSLOG_RAW") {
			t.Errorf("%s: asked for %q", name, asked)
		}
	}
}

func TestAJournalThatFailsIsAskedEverMoreRarely(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var at []time.Time
		const answers = 9
		keeper := keeping(nil, func(_ context.Context, _ []string, each func(line []byte)) error {
			if at = append(at, time.Now()); len(at) != answers && len(at) != answers+1 {
				return context.DeadlineExceeded
			}
			each([]byte(`{}`))
			return nil
		}, slog.New(slog.DiscardHandler))
		ctx, end := context.WithCancel(t.Context())
		defer end()
		go keeper.Run(ctx)
		until.StillAfter(6 * time.Hour)
		var pauses []time.Duration
		for index := range at[1:] {
			pauses = append(pauses, at[index+1].Sub(at[index])/time.Minute)
		}
		if want := []time.Duration{2, 4, 8, 16, 32, 60, 60, 60, 0, 1, 2, 4, 8, 16, 32}; !slices.Equal(pauses, want) {
			t.Errorf("the pauses are %d minutes, want %d", pauses, want)
		}
	})
}

func TestAFewFailuresNameTheirAddressWhenItIsTheOnlyOne(t *testing.T) {
	t.Parallel()
	guesser, neighbour := netip.MustParseAddr("192.168.1.9"), netip.MustParseAddr("192.168.1.10")
	at := time.Date(2026, 5, 4, 12, 30, 0, 0, time.UTC)
	keeper := keeping(nil, nil, slog.New(slog.DiscardHandler))
	guess := func(address netip.Addr) {
		keeper.addFailure(source{address: address, isFew: true}, at)
	}
	guess(guesser)
	guess(guesser)
	first := keeper.Waiting()
	wantCounts(t, first, map[string]int64{"a few 192.168.1.9": 2})
	keeper.Told(first)

	guess(guesser)
	guess(neighbour)
	guess(guesser)
	wantCounts(t, keeper.Waiting(), map[string]int64{"a few": 3})
}
