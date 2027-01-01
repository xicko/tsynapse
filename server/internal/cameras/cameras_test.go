package cameras

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func errAsClose(err error) (websocket.CloseError, bool) {
	return errors.AsType[websocket.CloseError](err)
}

func TestTheOwnerSeesTheCameraAndTheComputerKnowsWho(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	list := coretest.Decode[CameraList](t, r.asks(phone, http.MethodGet, "/devices/"+studio+"/cameras", nil, http.StatusOK))
	if len(list.Items) != 2 || list.Items[0].IsPhone || !list.Items[1].IsPhone {
		t.Fatalf("the cameras are %+v", list)
	}
	shown, open := r.looks()
	want := nodelink.CameraOpen{CameraID: builtIn, Quality: nodelink.CameraQuality{LongestSide: 640, FramesPerSecond: 10, BytesPerSecond: 300_000}, Login: me, Device: "phone", Language: "en"}
	if open.asked != want || shown.EndsAt.Sub(shown.CreatedAt) != time.Hour {
		t.Fatalf("the computer was asked %+v for %+v", open.asked, shown)
	}
	viewer, _ := r.dial(phone, shown.ID)
	open.gives(nodelink.CameraOutput{TakenAt: 1234, Picture: []byte("jpeg")})
	if got, err := r.read(viewer); err != nil || len(got) != 12 || binary.BigEndian.Uint64([]byte(got)) != 1234 || got[8:] != "jpeg" {
		t.Fatalf("the viewer sees %q, %v", got, err)
	}
	if err := viewer.Write(t.Context(), websocket.MessageText, []byte(`{"acknowledged":99,"quality":{"longestSide":320,"framesPerSecond":5,"bytesPerSecond":50000}}`)); err != nil {
		t.Fatal(err)
	}
	if input := open.hears(); input.Acknowledged != 12 || input.Quality == nil || input.Quality.LongestSide != 320 {
		t.Errorf("the computer hears %+v, want the new quality and no more than it sent", input)
	}
	open.gives(nodelink.CameraOutput{Ended: nodelink.CameraUnplugged})
	r.wantEnd(viewer, statusGone, nodelink.CameraUnplugged)
	r.wantAudit("camera.look studio succeeded", "camera.close studio succeeded")
}

func TestOnlyTheOwnerOfAComputerSeesItsCamera(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for _, test := range []struct {
		caller   identity.Caller
		computer string
		status   int
	}{
		{visitor, studio, http.StatusForbidden},
		{server, studio, http.StatusForbidden},
		{phone, "rack", http.StatusForbidden},
		{phone, "away", http.StatusServiceUnavailable},
		{phone, "nowhere", http.StatusNotFound},
	} {
		r.asks(test.caller, http.MethodGet, "/devices/"+test.computer+"/cameras", nil, test.status)
		r.asks(test.caller, http.MethodPost, "/camera-views", wish(test.computer, builtIn), test.status)
	}
	r.asks(phone, http.MethodPost, "/camera-views", wish(studio, "gone"), http.StatusNotFound)
	r.wantAudit("camera.look studio refused", "camera.look studio refused", "camera.look rack refused", "camera.look away failed", "camera.look nowhere refused", "camera.look studio refused")
	if len(r.opened) != 0 {
		t.Error("a camera was opened")
	}
}

func TestAComputerNeedsThePhoneForEachLook(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.fixture.Consents.Lasts = true
	r.asks(laptop, http.MethodPost, "/camera-views", wish(studio, builtIn), http.StatusForbidden)
	r.wantAudit("camera.look studio refused")
	asked := r.fixture.Consents.Asked()
	if len(r.opened) != 0 || len(asked) != 1 || asked[0].Detail != "Built-in" || asked[0].LastsFor != 0 || !asked[0].OnlyPhone || !strings.EqualFold(asked[0].Attempt, attempt) {
		t.Errorf("the phone is asked %+v", asked)
	}
}

func TestAViewBelongsToTheDeviceThatOpenedIt(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	shown, open := r.looks()
	for _, caller := range []identity.Caller{laptop, tablet, visitor, server} {
		if joined, status := r.dial(caller, shown.ID); joined != nil || status != http.StatusNotFound {
			t.Errorf("%s joins with %d", caller.DeviceID, status)
		}
	}
	r.asks(visitor, http.MethodDelete, "/camera-views/"+shown.ID, nil, http.StatusNotFound)
	viewer, _ := r.dial(phone, shown.ID)
	r.asks(laptop, http.MethodDelete, "/camera-views/"+shown.ID, nil, http.StatusNoContent)
	open.isClosed()
	r.wantEnd(viewer, statusGone, nodelink.CameraLeft)
	if actor := until.Received(t, r.actors.ended); actor.DeviceID != laptop.DeviceID {
		t.Errorf("the log names %+v, want who ended the view", actor)
	}
	_, open = r.looks()
	open.gives(nodelink.CameraOutput{Ended: nodelink.CameraStopped})
	if actor := until.Received(t, r.actors.ended); actor.DeviceID != studio || actor.Login != me {
		t.Errorf("the log names %+v, want the computer where somebody stopped it", actor)
	}
}

func TestThePicturesAreInNoLogOfTheHub(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	shown, open := r.looks()
	viewer, _ := r.dial(phone, shown.ID)
	secret := []byte("a face at the desk")
	open.gives(nodelink.CameraOutput{Picture: secret})
	if _, err := r.read(viewer); err != nil {
		t.Fatal(err)
	}
	open.gives(nodelink.CameraOutput{Picture: secret, Ended: "something new"})
	r.wantEnd(viewer, statusGone, nodelink.CameraOther)
	r.wantAudit("camera.look studio succeeded", "camera.close studio failed")
	written := r.log.String() + fmt.Sprintf("%+v", r.fixture.Audit.Entries())
	for _, form := range []string{string(secret), base64.StdEncoding.EncodeToString(secret), strings.Trim(fmt.Sprintf("%d", secret), "[]")} {
		if strings.Contains(written, form) {
			t.Errorf("the hub writes down the picture: %s", written)
		}
	}
}

func TestTheCameraClosesWhenNobodyLooks(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.service.limits.unseen = 50 * time.Millisecond
	_, unseen := r.looks()
	unseen.isClosed()
	r.service.limits.unseen, r.service.limits.left = patience, 50*time.Millisecond
	shown, lost := r.looks()
	viewer, _ := r.dial(phone, shown.ID)
	_ = viewer.CloseNow()
	lost.isClosed()
	r.service.limits.left = patience
	shown, left := r.looks()
	viewer, _ = r.dial(phone, shown.ID)
	_ = viewer.Close(websocket.StatusNormalClosure, "")
	left.isClosed()
}

func TestAViewerWhoComesBackSeesNewPictures(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	shown, open := r.looks()
	first, _ := r.dial(phone, shown.ID)
	open.gives(nodelink.CameraOutput{Picture: []byte("lost")})
	if _, err := r.read(first); err != nil {
		t.Fatal(err)
	}
	second, _ := r.dial(phone, shown.ID)
	r.wantEnd(first, statusReplaced, "")
	if input := open.hears(); input.Acknowledged != 12 {
		t.Fatalf("the computer waits for a picture that nobody gets: %+v", input)
	}
	open.gives(nodelink.CameraOutput{Picture: []byte("next")})
	if got, err := r.read(second); err != nil || !strings.HasSuffix(got, "next") {
		t.Fatalf("the viewer sees %q, %v", got, err)
	}
}

func TestADeviceWithoutAccessSeesNothingMore(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.service.limits.ping = 20 * time.Millisecond
	shown, open := r.looks()
	viewer, _ := r.dial(phone, shown.ID)
	r.access.isTaken.Store(true)
	open.isClosed()
	for {
		if _, err := r.read(viewer); err != nil {
			if closed, _ := errAsClose(err); closed.Code != statusGone {
				t.Errorf("the viewer leaves with %v", err)
			}
			return
		}
	}
}

func TestTheViewerReadsWhyThereIsNoPicture(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for refusal, want := range map[nodelink.CameraEnd]string{nodelink.CameraInUse: "camera:in-use", nodelink.CameraNobodyThere: "camera:nobody-there", "something new": "camera:other"} {
		r.refusal = refusal
		if answer := string(r.asks(phone, http.MethodPost, "/camera-views", wish(studio, builtIn), http.StatusConflict)); !strings.Contains(answer, want) {
			t.Errorf("%s is told as %s", refusal, answer)
		}
	}
}
