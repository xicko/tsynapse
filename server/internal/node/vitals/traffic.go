package vitals

import (
	"context"
	"math"

	"github.com/shirou/gopsutil/v4/net"
)

type traffic struct {
	last           map[string]net.IOCountersStat
	received, sent int64
}

func (t *traffic) add(counters []net.IOCountersStat) {
	seen := make(map[string]net.IOCountersStat, len(counters))
	for _, counter := range counters {
		if before, isKnown := t.last[counter.Name]; isKnown {
			t.received += grown(before.BytesRecv, counter.BytesRecv)
			t.sent += grown(before.BytesSent, counter.BytesSent)
		}
		seen[counter.Name] = counter
	}
	t.last = seen
}

func grown(before, after uint64) int64 {
	if after < before {
		return 0
	}
	passed := after - before
	if passed > math.MaxInt64 {
		return 0
	}
	return int64(passed)
}

func countCards(ctx context.Context) ([]net.IOCountersStat, error) {
	counters, err := net.IOCountersWithContext(ctx, true)
	if err != nil {
		return nil, err
	}
	isCard, err := realCards()
	if err != nil {
		return nil, err
	}
	var cards []net.IOCountersStat
	for _, counter := range counters {
		if isCard(counter.Name) {
			cards = append(cards, counter)
		}
	}
	return cards, nil
}
