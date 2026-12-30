package explorer

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	attic   = "n8"
	across  = `POST /explorer/jobs {"deviceId":"n8","kind":"copy","items":[{"placeId":"home","path":"a"}],"to":{"deviceId":"n7","placeId":"home","path":"b"}}`
	toOwn   = `POST /explorer/jobs {"deviceId":"n8","kind":"copy","items":[{"placeId":"home","path":"a"}],"to":{"deviceId":"HOST","placeId":"home","path":"b"}}`
	fromOwn = `POST /explorer/jobs {"deviceId":"HOST","kind":"move","items":[{"placeId":"home","path":"a"}],"to":{"deviceId":"n7","placeId":"home","path":"b"}}`
)

func newBetween(t *testing.T, answers map[string]any) *bench {
	t.Helper()
	all := map[string]any{
		nodelink.MethodExplorerAdmit: nodelink.ExplorerGuest{ID: "guest", Folder: "/home/ada/b"},
		nodelink.MethodExplorerSend:  nodelink.ExplorerJob{ID: "guest", Kind: "copy", State: "waiting", ToDeviceID: desk},
		nodelink.MethodExplorerVisit: nodelink.ExplorerSeen{SizeBytes: 5},
		nodelink.MethodExplorerJobs:  nodelink.ExplorerJobs{Items: []nodelink.ExplorerJob{{ID: "j1", ToDeviceID: desk}, {ID: "j2"}}}, nodelink.MethodExplorerAnswer: nodelink.ExplorerJob{},
		nodelink.MethodExplorerDoor: nodelink.ExplorerOpenDoor{Port: 7000, SenderKey: "sender", ReceiverKey: "receiver"},
	}
	maps.Copy(all, answers)
	b := newBench(t, all)
	b.fixture.Nodes.Linked = []string{desk, attic, coretest.Caller.DeviceID}
	return b
}

func (b *bench) methods() []string {
	var asked []string
	for _, one := range b.asked {
		asked = append(asked, one.deviceID+" "+one.method)
	}
	return asked
}

func TestACopyBetweenTwoComputersIsAdmittedFirst(t *testing.T) {
	t.Parallel()
	b := newBetween(t, nil)
	answer := send(coretest.Serve(t, b.service, coretest.Caller), across)
	coretest.WantStatus(t, answer.Code, http.StatusAccepted)
	if job := coretest.Decode[ExplorerJob](t, answer.Body.Bytes()); job.DeviceID != attic || job.ToDeviceID != desk {
		t.Errorf("the job is %+v", job)
	}
	if want := []string{desk + " " + nodelink.MethodExplorerAdmit, attic + " " + nodelink.MethodExplorerSend}; !slices.Equal(b.methods(), want) {
		t.Errorf("the computers were asked %q", b.methods())
	}
	if admitted, _ := b.asked[0].parameters.(nodelink.ExplorerAdmit); admitted.SenderID != attic || admitted.To.Path != "b" || admitted.Key != "made-up-key" {
		t.Errorf("the target was asked %+v", admitted)
	}
	if sending, _ := b.asked[1].parameters.(nodelink.ExplorerSending); sending.Host.DeviceID != desk || sending.Host.Guest.ID != "guest" {
		t.Errorf("the source was asked %+v", sending)
	}
	entries := b.fixture.Audit.Entries()
	if len(entries) != 2 || entries[0].Action != "explorer.admit" || entries[0].Target != desk || entries[1].Action != "explorer.send.copy" || entries[1].Target != attic {
		t.Errorf("the audit log has %+v", entries)
	}
}

func TestACopyThatDoesNotBeginLeavesNoPermit(t *testing.T) {
	t.Parallel()
	for name, step := range map[string]struct {
		answers map[string]any
		linked  []string
		line    string
		status  int
		says    string
		asked   []string
	}{
		"the source refuses": {
			answers: map[string]any{nodelink.MethodExplorerSend: nodelink.Errorf(nodelink.CodeExplorerBusy, "too much work")}, line: across, status: http.StatusConflict, says: "explorer:busy",
			asked: []string{"n7 explorer.admit", "n8 explorer.send", "n7 explorer.visit"},
		},
		"an older source": {
			answers: map[string]any{nodelink.MethodExplorerSend: nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown")}, line: across, status: http.StatusConflict, says: "tsynapse on n8 is too old",
			asked: []string{"n7 explorer.admit", "n8 explorer.send", "n7 explorer.visit"},
		},
		"an older target": {
			answers: map[string]any{nodelink.MethodExplorerAdmit: nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown")}, line: across, status: http.StatusConflict, says: "tsynapse on n7 is too old",
			asked: []string{"n7 explorer.admit"},
		},
		"a target that is away": {linked: []string{attic}, line: across, status: http.StatusServiceUnavailable, says: "tsynapse on n7 is not connected"},
		"another kind of work":  {line: strings.Replace(across, "copy", "unzip", 1), status: http.StatusUnprocessableEntity, says: "explorer:unsupported"},
	} {
		b := newBetween(t, step.answers)
		if step.linked != nil {
			b.fixture.Nodes.Linked = step.linked
		}
		answer := send(coretest.Serve(t, b.service, coretest.Caller), step.line)
		if answer.Code != step.status || !strings.Contains(answer.Body.String(), step.says) || !slices.Equal(b.methods(), step.asked) {
			t.Errorf("%s = %d %s, the computers were asked %q", name, answer.Code, answer.Body, b.methods())
		}
	}
}

func TestFilesBetweenTwoComputersNeedThePhone(t *testing.T) {
	t.Parallel()
	b := newBetween(t, nil)
	b.fixture.Consents.Phones = []string{phone}
	computer := coretest.Serve(t, b.service, coretest.Caller)
	own := coretest.Caller.DeviceID
	for _, step := range []struct {
		line, subject string
	}{{across, desk}, {atHost(own, fromOwn), desk}, {atHost(own, toOwn), attic}, {`POST /explorer/jobs/j1/answers?deviceId=` + own + ` {"whenThere":"replace"}`, desk}, {`POST /explorer/jobs/j1/retry?deviceId=` + own, desk}} {
		b.asked = nil
		before := len(b.fixture.Consents.Asked())
		coretest.WantStatus(t, send(computer, step.line).Code, http.StatusForbidden)
		if asked := b.fixture.Consents.Asked(); len(asked) != before+1 || asked[before].Subject != step.subject || asked[before].Kind != changeConsent {
			t.Errorf("%s: the phone was asked %+v", step.line, asked)
		}
		if slices.ContainsFunc(b.asked, func(one asked) bool { return one.method != nodelink.MethodExplorerJobs }) {
			t.Errorf("%s: the computers were asked %q", step.line, b.methods())
		}
	}
	for _, line := range []string{`{"whenThere":"skip"}`, `{"whenThere":"replace"}`} {
		job := map[bool]string{true: "j1", false: "j2"}[strings.Contains(line, "skip")]
		coretest.WantStatus(t, send(computer, `POST /explorer/jobs/`+job+`/answers?deviceId=`+own+` `+line).Code, http.StatusOK)
	}
	b.fixture.Consents.Lasts = true
	coretest.WantStatus(t, send(computer, across).Code, http.StatusAccepted)
}

func (b *bench) linked(method string, asked, answer any) error {
	b.Helper()
	body, err := json.Marshal(asked)
	if err != nil {
		b.Fatal(err)
	}
	told, err := b.service.LinkHandlers(attic)[method](b.Context(), body, nil)
	if err != nil {
		return err
	}
	if body, err = json.Marshal(told); err == nil {
		err = json.Unmarshal(body, answer)
	}
	return err
}

func TestAComputerVisitsAnotherOnlyUnderItsOwnName(t *testing.T) {
	t.Parallel()
	b := newBetween(t, nil)
	var seen nodelink.ExplorerSeen
	visit := nodelink.ExplorerVisit{Guest: "guest", SenderID: "somebody else", Do: nodelink.VisitLook}
	if err := b.linked(nodelink.MethodExplorerThere, nodelink.ExplorerThere{DeviceID: desk, Visit: visit}, &seen); err != nil || seen.SizeBytes != 5 {
		t.Errorf("the visit answers %+v, %v", seen, err)
	}
	visit.SenderID = attic
	b.onlyAsked(asked{desk, nodelink.MethodExplorerVisit, visit})

	b.asked = nil
	b.fixture.Devices.Items = []core.Device{{ID: desk, Address: netip.MustParseAddr("100.64.0.7")}}
	var met nodelink.ExplorerMet
	if err := b.linked(nodelink.MethodExplorerMeet, nodelink.ExplorerMeet{DeviceID: desk, Guest: "guest"}, &met); err != nil || met.ComputerURL != "http://100.64.0.7:7000" || met.SenderKey != "sender" {
		t.Errorf("the introduction is %+v, %v", met, err)
	}
	b.onlyAsked(asked{desk, nodelink.MethodExplorerDoor, nodelink.ExplorerDoor{Guest: "guest", SenderID: attic, Address: netip.MustParseAddr("100.64.0.7")}})
	delete(b.fixture.Nodes.Handlers, nodelink.MethodExplorerVisit)
	if err := b.linked(nodelink.MethodExplorerThere, nodelink.ExplorerThere{DeviceID: desk}, &seen); !nodelink.HasCode(err, nodelink.CodeExplorerUnreachable) {
		t.Errorf("a computer that is away answers %v", err)
	}
}

func TestAPieceForAComputerThatIsAwayHoldsNoPlace(t *testing.T) {
	t.Parallel()
	b := newBetween(t, nil)
	delete(b.fixture.Nodes.Handlers, nodelink.MethodExplorerVisit)
	for range 2 * mostOfOneDevice {
		var given nodelink.ExplorerTicket
		if err := b.linked(nodelink.MethodExplorerRelay, nodelink.ExplorerRelay{DeviceID: desk, Length: 5}, &given); err != nil {
			t.Fatal(err)
		}
		visit := nodelink.ExplorerVisit{Guest: "guest", Do: nodelink.VisitPut, Length: 5, Ticket: given.Ticket}
		if err := b.linked(nodelink.MethodExplorerThere, nodelink.ExplorerThere{DeviceID: desk, Visit: visit}, nil); !nodelink.HasCode(err, nodelink.CodeExplorerUnreachable) {
			t.Fatalf("a computer that is away answers %v", err)
		}
	}
	if left := len(b.service.tickets.waiting) + len(b.service.tickets.relayed) + len(b.service.tickets.open); left != 0 {
		t.Errorf("%d tickets are left", left)
	}
}

func TestAPieceGoesThroughTheHubToOneComputer(t *testing.T) {
	t.Parallel()
	b := newContentBench(t, "a", nil)
	var given nodelink.ExplorerTicket
	relay := func(asked nodelink.ExplorerRelay) error {
		return (&bench{T: t, service: b.service}).linked(nodelink.MethodExplorerRelay, asked, &given)
	}
	for _, wrong := range []nodelink.ExplorerRelay{{DeviceID: attic, Length: 5}, {DeviceID: desk}, {DeviceID: desk, Length: nodelink.LargestExplorerPiece + 1}} {
		if err := relay(wrong); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%+v gives %v", wrong, err)
		}
	}
	if err := relay(nodelink.ExplorerRelay{DeviceID: desk, Length: 5}); err != nil {
		t.Fatal(err)
	}
	collect := func(deviceID string) (int, string) {
		server := b.serve(identity.Caller{DeviceID: deviceID, Tags: []string{"tag:server"}})
		request, err := http.NewRequestWithContext(context.WithoutCancel(t.Context()), http.MethodGet, server.URL+httpx.BasePath+"/explorer/tickets/"+given.Ticket, nil)
		if err != nil {
			t.Fatal(err)
		}
		answer, err := server.Client().Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = answer.Body.Close() }()
		content, err := io.ReadAll(answer.Body)
		if err != nil {
			t.Fatal(err)
		}
		return answer.StatusCode, string(content)
	}
	if status, _ := collect("n9"); status != http.StatusNotFound {
		t.Errorf("another computer gets %d", status)
	}
	posted := make(chan int, 1)
	go func() { posted <- b.post(attic, given.Ticket, 5, bytes.NewReader([]byte("hello"))) }()
	if status, content := collect(desk); status != http.StatusOK || content != "hello" {
		t.Errorf("the piece is %d %q", status, content)
	}
	if status := until.Received(t, posted); status != http.StatusNoContent {
		t.Errorf("the sender hears %d", status)
	}
	if status, _ := collect(desk); status != http.StatusNotFound {
		t.Errorf("a second time it is %d", status)
	}
	if left := len(b.service.tickets.waiting) + len(b.service.tickets.relayed) + len(b.service.tickets.open); left != 0 {
		t.Errorf("%d tickets are left", left)
	}
}
