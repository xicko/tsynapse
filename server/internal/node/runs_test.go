package node

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"testing/synctest"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestOnlyWhatTheHubChangedStartsAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		agent := &fakeExecutor{capability: nodelink.CapabilityAgent}
		wake := &fakeExecutor{capability: nodelink.CapabilityWake}
		ctx, unlink := context.WithCancel(t.Context())
		group, ctx := errgroup.WithContext(ctx)
		started := &runs{ctx: ctx, group: group, hub: &fakeHub{}, logger: slog.New(slog.DiscardHandler), restarts: map[nodelink.Capability]context.CancelFunc{}}
		for _, executor := range []*fakeExecutor{agent, wake} {
			started.start(newOffer(t.Context(), executor, started.logger, func() {}))
		}
		synctest.Wait()
		for range 2 {
			body, err := json.Marshal(nodelink.TrustChanged{Capabilities: []nodelink.Capability{nodelink.CapabilityAgent, nodelink.CapabilityADB}})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := started.trustChanged(t.Context(), body, nil); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
		}
		if agents, wakes := agent.count(&agent.runs), wake.count(&wake.runs); agents != 3 || wakes != 1 {
			t.Fatalf("agents started %d times and wake %d times, want 3 and 1", agents, wakes)
		}
		unlink()
		if err := group.Wait(); !errors.Is(err, context.Canceled) {
			t.Fatalf("the link ended with %v", err)
		}
	})
}
