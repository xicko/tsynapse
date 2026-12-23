package nodes

import (
	"encoding/hex"
	"net/http"
	"testing"

	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tailcfg"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/hubproof"
)

func (h *harness) runsOn(device tailcfg.StableNodeID) {
	h.fixture.Tailnet.Value = &ipnstate.Status{Self: &ipnstate.PeerStatus{ID: device}}
}

func TestTheHubProvesItselfWithOneKeyOnEveryServer(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	var keys []string
	for _, device := range []tailcfg.StableNodeID{"nOLD1CNTRL", "nOLD1CNTRL", "nNEW2CNTRL"} {
		h.runsOn(device)
		h.restart()
		challenge := hubproof.NewChallenge()
		response := coretest.Serve(t, h.service, coretest.Caller).Get(hubproof.Path + "?challenge=" + hex.EncodeToString(challenge))
		coretest.WantStatus(t, response.Code, http.StatusOK)
		proof := coretest.Decode[hubproof.Proof](t, response.Body.Bytes())
		if err := proof.Check(challenge, string(device)); err != nil {
			t.Fatal(err)
		}
		keys = append(keys, string(proof.PublicKey))
	}
	if keys[0] != keys[1] || keys[1] != keys[2] {
		t.Fatalf("the keys are %x", keys)
	}
}

func TestAHubThatDoesNotKnowItsDeviceProvesNothing(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.runsOn("")
	api := coretest.Serve(t, h.service, coretest.Caller)
	path := hubproof.Path + "?challenge=" + hex.EncodeToString(hubproof.NewChallenge())
	coretest.WantStatus(t, api.Get(path).Code, http.StatusServiceUnavailable)
	coretest.WantStatus(t, api.Get(hubproof.Path+"?challenge=short").Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, api.Get(hubproof.Path).Code, http.StatusUnprocessableEntity)
}
