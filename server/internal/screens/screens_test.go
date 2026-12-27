package screens

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/coder/websocket"
	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func packet(text string) nodelink.ScreenOutput {
	return nodelink.ScreenOutput{Packet: []byte(text)}
}

func TestAScreenReachesItsViewerFromTheFirstPacketOn(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, phone := rig.open()
	if want := (nodelink.ScreenQuality{LongestSide: 1280, BitRate: 4_000_000, FramesPerSecond: 60}); phone.request.Quality != want || phone.request.Serial != phoneSerial {
		t.Fatalf("the node was asked for %+v", phone.request)
	}
	if opened.DeviceID != phoneID || opened.NodeID != nodeID {
		t.Fatalf("opened = %+v", opened)
	}
	phone.send(packet("size"))
	phone.send(packet("first"))
	viewer := rig.join(opened.ID)
	viewer.sees("size")
	viewer.sees("first")
	phone.send(packet("second"))
	viewer.sees("second")
	phone.send(nodelink.ScreenOutput{Skipped: true})
	if kind, text := viewer.receive(); kind != websocket.MessageText || text != `{"skipped":true}` {
		t.Fatalf("received %v %q", kind, text)
	}
	viewer.send(websocket.MessageBinary, "touch")
	if input := phone.hears(); string(input.Control) != "touch" {
		t.Fatalf("the node heard %+v", input)
	}
	viewer.send(websocket.MessageText, `{"acknowledged":42,"quality":{"longestSide":640,"bitRate":400000,"framesPerSecond":15},"dark":true,"again":true}`)
	input := phone.hears()
	if input.Acknowledged != 42 || input.Quality == nil || input.Quality.LongestSide != 640 || input.Dark == nil || !*input.Dark || !input.Again {
		t.Fatalf("the node heard %+v", input)
	}
	_ = viewer.connection.Close(websocket.StatusNormalClosure, "")
	phone.isLeft()
	rig.wantAudit("adb.screen phone succeeded", "adb.screen.close phone succeeded")
	rig.fixture.Security.WantNoted(t, core.SecurityEvent{Kind: core.PhoneControlled, DeviceID: "phone"})
}

func TestAViewerWhoLosesTheConnectionComesBack(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, phone := rig.open()
	first := rig.join(opened.ID)
	phone.send(packet("seen"))
	first.sees("seen")
	_ = first.connection.CloseNow()
	if input := phone.hears(); input.Watched == nil || *input.Watched {
		t.Fatalf("the node heard %+v, want that nobody looks", input)
	}
	phone.send(packet("missed"))
	second := rig.join(opened.ID)
	if input := phone.hears(); input.Watched == nil || !*input.Watched {
		t.Fatalf("the node heard %+v, want that somebody looks again", input)
	}
	phone.send(packet("fresh"))
	if _, text := second.receive(); text != "fresh" && text != "missed" {
		t.Fatalf("received %q", text)
	}
	third := rig.join(opened.ID)
	for {
		if _, _, err := second.connection.Read(t.Context()); err != nil {
			if status := websocket.CloseStatus(err); status != statusReplaced {
				t.Fatalf("the second viewer left with %d, want %d", status, statusReplaced)
			}
			break
		}
	}
	_ = third.connection.CloseNow()
	phone.isLeft()
	rig.wantAudit("adb.screen phone succeeded", "adb.screen.close phone succeeded")
}

func TestAScreenThatNobodyLooksAtEnds(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.service.limits.unseen = rig.service.limits.left
	opened, phone := rig.open()
	phone.isLeft()
	rig.wantAudit("adb.screen phone succeeded", "adb.screen.close phone succeeded")
	until.True(t, "the screen is forgotten", func() bool {
		_, status := rig.dial(me, opened.ID)
		return status == http.StatusNotFound
	})
}

func TestAClosedScreen(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, phone := rig.open()
	viewer := rig.join(opened.ID)
	rig.request(stranger, http.MethodDelete, "/screens/"+opened.ID, nil, http.StatusNotFound)
	if _, status := rig.dial(stranger, opened.ID); status != http.StatusNotFound {
		t.Fatalf("a stranger joins with %d", status)
	}
	rig.request(me, http.MethodDelete, "/screens/"+opened.ID, nil, http.StatusNoContent)
	phone.isLeft()
	if status := viewer.closedWith(); status != statusGone {
		t.Fatalf("closed with %d, want %d", status, statusGone)
	}
}

func TestWhyAScreenWasLost(t *testing.T) {
	t.Parallel()
	for name, isEarly := range map[string]bool{"while somebody looks": false, "before the first look": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rig := newRig(t)
			rig.service.limits.left = patience
			opened, phone := rig.open()
			var viewer *client
			if !isEarly {
				viewer = rig.join(opened.ID)
			}
			phone.end <- nodelink.Errorf(nodelink.CodeUnavailable, "the phone stopped to show its screen")
			rig.wantAudit("adb.screen phone succeeded", "adb.screen.close phone failed")
			if isEarly {
				viewer = rig.join(opened.ID)
			}
			_, text := viewer.receive()
			var notice struct{ Problem huma.ErrorModel }
			if err := json.Unmarshal([]byte(text), &notice); err != nil || notice.Problem.Status != http.StatusServiceUnavailable || !strings.Contains(notice.Problem.Detail, "stopped") {
				t.Fatalf("received %q, want the reason", text)
			}
			if status := viewer.closedWith(); status != statusGone {
				t.Fatalf("closed with %d, want %d", status, statusGone)
			}
		})
	}
}

func TestAScreenThatDoesNotOpen(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.request(nobody, http.MethodPost, "/screens", wish(1280), http.StatusForbidden)
	rig.request(me, http.MethodPost, "/screens", wish(20), http.StatusUnprocessableEntity)
	rig.wantAudit()
	if answer := rig.request(me, http.MethodPost, "/screens", wish(160), http.StatusServiceUnavailable); !strings.Contains(string(answer), "Connection refused") {
		t.Fatalf("answer = %s", answer)
	}
	rig.wantAudit("adb.screen phone failed")
	rig.fixture.Security.WantNoted(t)
	rig.fixture.Phones.Err = core.Problem(http.StatusConflict, "adb:offline", "This phone is offline.")
	if answer := rig.request(me, http.MethodPost, "/screens", wish(1280), http.StatusConflict); !strings.Contains(string(answer), "adb:offline") {
		t.Fatalf("answer = %s", answer)
	}
}

func TestAnOlderNodeIsNamed(t *testing.T) {
	t.Parallel()
	rig := (&rig{t: t}).build(nil)
	answer := string(rig.request(me, http.MethodPost, "/screens", wish(1280), http.StatusServiceUnavailable))
	if !strings.Contains(answer, olderNode) || !strings.Contains(answer, "tsynapse on Studio is too old") {
		t.Fatalf("answer = %s", answer)
	}
	rig.wantAudit("adb.screen phone failed")
}

func TestOnePersonLooksAtAFewScreensOnly(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	var last Screen
	for range screensPerLogin {
		last, _ = rig.open()
	}
	rig.request(me, http.MethodPost, "/screens", wish(1280), http.StatusConflict)
	rig.request(me, http.MethodDelete, "/screens/"+last.ID, nil, http.StatusNoContent)
	until.True(t, "there is room again", func() bool {
		rig.service.mutex.Lock()
		defer rig.service.mutex.Unlock()
		return rig.service.held[me] < screensPerLogin
	})
	rig.open()
}

func TestAMessageThatNobodyUnderstandsEndsTheSocket(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, _ := rig.open()
	for _, text := range []string{"no JSON", `{"acknowledged":-1}`, `{"quality":{"longestSide":1}}`} {
		viewer := rig.join(opened.ID)
		viewer.send(websocket.MessageText, text)
		if status := viewer.closedWith(); status != websocket.StatusPolicyViolation {
			t.Fatalf("%s closed with %d", text, status)
		}
	}
}
