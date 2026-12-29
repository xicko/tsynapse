//go:build darwin || linux

package terminals

import (
	"errors"
	"net/http"
	"testing"

	"github.com/coder/websocket"
)

func TestATerminalOnAnotherComputerNeedsThePhone(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.fixture.Consents.Phones = []string{"phone"}
	wanted := map[string]any{"nodeId": nodeID}
	open := func(device string, want int) {
		rig.device = device
		rig.request(me, http.MethodPost, "/terminals", wanted, want)
	}
	open("laptop", http.StatusForbidden)
	open(nodeID, http.StatusCreated)
	open("phone", http.StatusCreated)
	wanted["typed"] = "make deploy"
	open("laptop", http.StatusForbidden)
	asked := rig.fixture.Consents.Asked()
	if len(asked) != 2 || asked[1].Detail != "make deploy" {
		t.Fatalf("the phone is asked %+v", asked)
	}
}

func TestAnOpenTerminalOfAnotherComputerNeedsThePhone(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.device = "phone"
	opened, shell := rig.open()
	rig.fixture.Consents.Phones = []string{"phone"}
	joins := "/terminals/" + opened.ID + "/joins"

	rig.device = "laptop"
	_, _, err := rig.join(opened.ID).connection.Read(t.Context())
	var closed websocket.CloseError
	if !errors.As(err, &closed) || closed.Code != websocket.StatusPolicyViolation || closed.Reason != needsPhoneReason {
		t.Fatalf("a computer that joins gets %v", err)
	}
	if asked := rig.fixture.Consents.Asked(); len(asked) != 0 {
		t.Fatalf("a socket alone asked the phone: %+v", asked)
	}
	rig.request(me, http.MethodPost, joins, nil, http.StatusForbidden)
	for _, device := range []string{nodeID, "phone"} {
		rig.device = device
		rig.request(me, http.MethodPost, joins, nil, http.StatusNoContent)
	}

	rig.device = "laptop"
	rig.fixture.Consents.Phones = nil
	rig.request(me, http.MethodPost, joins, nil, http.StatusNoContent)
	rig.fixture.Consents.Phones = []string{"phone"}
	rig.join(opened.ID).send(websocket.MessageBinary, "one")
	if got := shell.input(t); string(got.Data) != "one" {
		t.Fatalf("the shell received %+v", got)
	}
	rig.device = "desk"
	rig.request(me, http.MethodPost, joins, nil, http.StatusForbidden)
}

func TestCommandsOnAPhoneNeedThePhone(t *testing.T) {
	t.Parallel()
	owner := newPhoneOwner(t)
	owner.fixture.Consents.Phones = []string{"tablet"}
	owner.device = "laptop"
	owner.request(me, http.MethodPost, "/terminals", map[string]any{"deviceId": phoneID, "arguments": []string{"logcat"}}, http.StatusForbidden)
	owner.device = nodeID
	owner.show("logcat")
}
