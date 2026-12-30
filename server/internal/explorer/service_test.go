package explorer

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/audit"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const desk = "n7"

type asked struct {
	deviceID, method string
	parameters       any
}

type bench struct {
	*testing.T

	fixture *coretest.Fixture
	service *Service
	asked   []asked
}

func newBench(t *testing.T, answers map[string]any) *bench {
	t.Helper()
	b := &bench{T: t, fixture: coretest.New(nil)}
	b.fixture.Nodes.Handlers = map[string]coretest.NodeHandler{}
	for method, answer := range answers {
		b.fixture.Nodes.Handlers[method] = func(nodeID string, parameters any) (any, error) {
			b.asked = append(b.asked, asked{nodeID, method, parameters})
			if refusal, isRefusal := answer.(error); isRefusal {
				return nil, refusal
			}
			return answer, nil
		}
	}
	b.service = New(b.fixture.Dependencies)
	return b
}

func (b *bench) post(path, body string) *httptest.ResponseRecorder {
	b.Helper()
	return coretest.Serve(b.T, b.service, coretest.Caller).Post(path, "Content-Type: application/json", "Idempotency-Key: made-up-key", strings.NewReader(body))
}

func (b *bench) onlyAsked(want asked) {
	b.Helper()
	if len(b.asked) != 1 || !reflect.DeepEqual(b.asked[0], want) {
		b.Errorf("the device was asked %+v, want %+v", b.asked, want)
	}
}

func TestAFolderIsAskedFromItsDevice(t *testing.T) {
	t.Parallel()
	size := int64(12)
	b := newBench(t, map[string]any{nodelink.MethodExplorerList: nodelink.ExplorerFolder{
		Items: []nodelink.ExplorerEntry{{Name: "deep", Kind: "folder"}, {Name: "a & b.txt", Kind: "file", SizeBytes: &size}}, Total: 7, NextCursor: "next", Mark: "made-by-n7", CanWrite: true,
	}})
	query := "?deviceId=" + desk + "&placeId=home&path=" + url.QueryEscape("Holiday/2026") + "&sort=size&descending=true&hidden=true&search=a+b&limit=2&cursor=now"
	response := coretest.Serve(t, b.service, coretest.Caller).Get("/explorer/entries" + query)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	folder := coretest.Decode[ExplorerFolder](t, response.Body.Bytes())
	if len(folder.Items) != 2 || *folder.Items[1].SizeBytes != size || folder.Total != 7 || folder.NextCursor != "next" || folder.Mark != "made-by-n7" || !folder.CanWrite {
		t.Errorf("the folder is %s", response.Body)
	}
	b.onlyAsked(asked{desk, nodelink.MethodExplorerList, nodelink.ExplorerList{
		ExplorerSpot: nodelink.ExplorerSpot{PlaceID: "home", Path: "Holiday/2026"}, Sort: "size", Descending: true, Hidden: true, Search: "a b", Limit: 2, Cursor: "now",
	}})
	if entries := b.fixture.Audit.Entries(); len(entries) != 0 {
		t.Errorf("a look left %+v", entries)
	}
}

func TestAPathNeverLeavesItsPlace(t *testing.T) {
	t.Parallel()
	b := newBench(t, map[string]any{nodelink.MethodExplorerList: nodelink.ExplorerFolder{}, nodelink.MethodExplorerRename: nodelink.ExplorerEntry{}})
	served := coretest.Serve(t, b.service, coretest.Caller)
	for _, path := range []string{"/etc", "..", "a/../../b", "a//b", "a/", "‛2E‛2E/‛2E‛2E/etc", "a‛2Fb", "a‛00", "‛"} {
		response := served.Get("/explorer/entries?deviceId=" + desk + "&placeId=home&path=" + url.QueryEscape(path))
		if response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), "urn:tsynapse:explorer:bad-name") {
			t.Errorf("%q = %d %s", path, response.Code, response.Body)
		}
	}
	for _, name := range []string{"..", "a/b"} {
		response := b.post("/explorer/renames", `{"at":{"deviceId":"n7","placeId":"home","path":"a"},"name":"`+name+`"}`)
		coretest.WantStatus(t, response.Code, http.StatusUnprocessableEntity)
	}
	response := b.post("/explorer/renames", `{"at":{"deviceId":"n7","placeId":"home","path":""},"name":"b"}`)
	coretest.WantStatus(t, response.Code, http.StatusUnprocessableEntity)
	if len(b.asked) != 0 {
		t.Errorf("the device was asked %+v", b.asked)
	}
}

func TestAnOlderComputerSaysThatItIsOld(t *testing.T) {
	t.Parallel()
	b := newBench(t, map[string]any{nodelink.MethodExplorerPlaces: nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown")})
	response := coretest.Serve(t, b.service, coretest.Caller).Get("/explorer/places?deviceId=" + desk)
	if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "urn:tsynapse:explorer:older-node") {
		t.Errorf("an older computer = %d %s", response.Code, response.Body)
	}
}

func TestOnlyAPersonLooksAtFiles(t *testing.T) {
	t.Parallel()
	b := newBench(t, map[string]any{nodelink.MethodExplorerPlaces: nodelink.ExplorerPlaces{}})
	machine := identity.Caller{DeviceID: "n9", Tags: []string{"tag:server"}}
	response := coretest.Serve(t, b.service, machine).Get("/explorer/places?deviceId=" + desk)
	coretest.WantStatus(t, response.Code, http.StatusForbidden)
	if len(b.asked) != 0 {
		t.Errorf("the device was asked %+v", b.asked)
	}
}

func TestARefusalKeepsItsCode(t *testing.T) {
	t.Parallel()
	for code, status := range statuses {
		b := newBench(t, map[string]any{nodelink.MethodExplorerLook: nodelink.Errorf(code, "because of that")})
		response := coretest.Serve(t, b.service, coretest.Caller).Get("/explorer/entry?deviceId=" + desk + "&placeId=home&path=a")
		if want := `"type":"urn:tsynapse:` + kindOf(code) + `"`; response.Code != status || !strings.Contains(response.Body.String(), want) {
			t.Errorf("%s = %d %s", code, response.Code, response.Body)
		}
	}
}

func TestAChangeIsInTheAuditLogWithoutANameOfAFile(t *testing.T) {
	t.Parallel()
	b := newBench(t, map[string]any{
		nodelink.MethodExplorerMakeFolder: nodelink.ExplorerEntry{Name: "Secret plans", Kind: "folder"},
		nodelink.MethodExplorerRename:     nodelink.Errorf(nodelink.CodeExplorerExists, "the name is taken"),
		nodelink.MethodExplorerStart:      nodelink.ExplorerJob{ID: "j1", Kind: "trash", State: "running"},
	})
	at := `{"deviceId":"n7","placeId":"home","path":"Secret plans"}`
	coretest.WantStatus(t, b.post("/explorer/folders", `{"at":`+at+`,"name":"Secret plans"}`).Code, http.StatusCreated)
	coretest.WantStatus(t, b.post("/explorer/renames", `{"at":`+at+`,"name":"b"}`).Code, http.StatusConflict)
	started := b.post("/explorer/jobs", `{"deviceId":"n7","kind":"trash","items":[{"placeId":"home","path":"Secret plans"}]}`)
	coretest.WantStatus(t, started.Code, http.StatusAccepted)
	var got []string
	for _, entry := range b.fixture.Audit.Entries() {
		got = append(got, entry.Action+" "+entry.Target+" "+string(entry.Outcome))
	}
	want := []string{"explorer.makeFolder n7 " + string(core.Succeeded), "explorer.rename n7 " + string(core.Failed), "explorer.start.trash n7 " + string(core.Succeeded)}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the audit log has %q, want %q", got, want)
	}
}

func TestTheAuditLogTellsWhoRefusedAndWhoOnlyDidNotAnswer(t *testing.T) {
	t.Parallel()
	body := `{"deviceId":"n7","kind":"trash","items":[{"placeId":"home","path":"a"}]}`
	for want, step := range map[core.Outcome]struct {
		caller identity.Caller
		answer any
	}{
		core.Refused:    {identity.Caller{DeviceID: "n9", Tags: []string{"tag:server"}}, nodelink.ExplorerJob{ID: "j1"}},
		core.Failed:     {coretest.Caller, nodelink.Errorf(nodelink.CodeExplorerDenied, "the account may not do it")},
		core.Unanswered: {coretest.Caller, context.DeadlineExceeded},
	} {
		b := newBench(t, map[string]any{nodelink.MethodExplorerStart: step.answer})
		coretest.Serve(t, b.service, step.caller).Post("/explorer/jobs", "Content-Type: application/json", "Idempotency-Key: made-up-key", strings.NewReader(body))
		if entries := b.fixture.Audit.Entries(); len(entries) != 1 || entries[0].Outcome != want {
			t.Errorf("the audit log has %+v, want %s", entries, want)
		}
	}
	for err, want := range map[error]core.Outcome{nodelink.ErrDisconnected: core.Unanswered, nodelink.ErrNeverSent: core.Failed, nodelink.Errorf(nodelink.CodeExplorerUnreachable, "the disk is slow"): core.Unanswered} {
		b := newBench(t, map[string]any{nodelink.MethodExplorerStart: err})
		b.post("/explorer/jobs", body)
		if entries := b.fixture.Audit.Entries(); len(entries) != 1 || entries[0].Outcome != want {
			t.Errorf("%v leaves %+v, want %s", err, entries, want)
		}
	}
}

func TestAPasswordOfAServerGoesOnlyToItsComputer(t *testing.T) {
	t.Parallel()
	const secret = "made-up-secret"
	b := newBench(t, map[string]any{
		nodelink.MethodExplorerCheckServer: nodelink.ExplorerServerCheck{State: "unknown_key", Reason: "compare it", Fingerprint: "SHA256:abc"},
		nodelink.MethodExplorerKeepServer:  nodelink.ExplorerPlace{ID: "server:one", Kind: "server", Server: "sftp", Name: "Attic", State: "ready", Can: []string{"links"}, Address: &nodelink.ExplorerAddress{Host: "attic", Login: "ada"}},
	})
	const body = `{"deviceId":"n7","server":"sftp","host":"attic","login":"ada","password":"` + secret + `"`
	checked := b.post("/explorer/server-checks", body+`}`)
	coretest.WantStatus(t, checked.Code, http.StatusOK)
	if told := coretest.Decode[ExplorerServerCheck](t, checked.Body.Bytes()); told.State != "unknown_key" || told.Fingerprint != "SHA256:abc" {
		t.Errorf("the check is %s", checked.Body)
	}
	added := b.post("/explorer/servers", body+`,"trustFingerprint":"SHA256:abc"}`)
	coretest.WantStatus(t, added.Code, http.StatusCreated)
	if told := coretest.Decode[ExplorerPlace](t, added.Body.Bytes()); told.Address == nil || told.Address.Host != "attic" || told.Address.Login != "ada" {
		t.Errorf("the place is %s", added.Body)
	}
	server, isServer := b.asked[1].parameters.(nodelink.ExplorerServer)
	if !isServer || *server.Password != secret || server.TrustFingerprint != "SHA256:abc" || server.Port != nil || server.PlaceID != "" {
		t.Errorf("the computer was asked for %+v", b.asked[1].parameters)
	}
	entries := b.fixture.Audit.Entries()
	if want := []coretest.AuditEntry{{Action: nodelink.MethodExplorerKeepServer, Target: desk, Outcome: core.Succeeded}}; !reflect.DeepEqual(entries, want) {
		t.Errorf("the audit log has %+v", entries)
	}
	refused := b.post("/explorer/servers", body+`,"port":"`+secret+`","later":1}`)
	coretest.WantStatus(t, refused.Code, http.StatusUnprocessableEntity)
	if strings.Contains(checked.Body.String()+added.Body.String(), secret) {
		t.Error("an answer has the password")
	}
}

func TestAServerThatIsAwayWasNotAdded(t *testing.T) {
	t.Parallel()
	b := newBench(t, map[string]any{nodelink.MethodExplorerKeepServer: nodelink.Errorf(nodelink.CodeExplorerUnreachable, "the server does not answer")})
	coretest.WantStatus(t, b.post("/explorer/servers", `{"deviceId":"n7","server":"sftp","host":"attic"}`).Code, http.StatusGatewayTimeout)
	if entries := b.fixture.Audit.Entries(); len(entries) != 1 || entries[0].Outcome != core.Failed {
		t.Errorf("the audit log has %+v", entries)
	}
}

func TestAJobNamesAFolderOnlyWhenItNeedsOne(t *testing.T) {
	t.Parallel()
	b := newBench(t, map[string]any{nodelink.MethodExplorerStart: nodelink.ExplorerJob{ID: "j1", Kind: "copy", State: "waiting"}})
	const items, to = `"items":[{"placeId":"home","path":"a"}]`, `"to":{"deviceId":"n7","placeId":"home","path":""}`
	for body, status := range map[string]int{
		`{"deviceId":"n7","kind":"copy",` + items + `,` + to + `}`:                                                    http.StatusAccepted,
		`{"deviceId":"n7","kind":"zip","name":"a.zip",` + items + `,` + to + `}`:                                      http.StatusAccepted,
		`{"deviceId":"n7","kind":"zip",` + items + `,` + to + `}`:                                                     http.StatusUnprocessableEntity,
		`{"deviceId":"n7","kind":"copy",` + items + `}`:                                                               http.StatusUnprocessableEntity,
		`{"deviceId":"n7","kind":"delete",` + items + `,` + to + `}`:                                                  http.StatusUnprocessableEntity,
		`{"deviceId":"n7","kind":"unzip",` + items + `,"to":{"deviceId":"n8","placeId":"home","path":""}}`:            http.StatusUnprocessableEntity,
		`{"deviceId":"n7","kind":"trash","allIn":{"placeId":"home","path":"","except":["a"],"mark":"made-by-n7"}}`:    http.StatusAccepted,
		`{"deviceId":"n7","kind":"trash","allIn":{"placeId":"home","path":""}}`:                                       http.StatusUnprocessableEntity,
		`{"deviceId":"n7","kind":"trash",` + items + `,"allIn":{"placeId":"home","path":"","mark":"made-by-n7"}}`:     http.StatusUnprocessableEntity,
		`{"deviceId":"n7","kind":"trash","allIn":{"placeId":"home","path":"","except":["../x"],"mark":"made-by-n7"}}`: http.StatusUnprocessableEntity,
		`{"deviceId":"n7","kind":"trash","allIn":{"placeId":"home","path":"","seenAt":"2099-01-02T03:04:05Z"}}`:       http.StatusUnprocessableEntity,
		`{"deviceId":"n7","kind":"trash"}`:                                                                            http.StatusUnprocessableEntity,
		`{"deviceId":"n7","kind":"trash","items":[]}`:                                                                 http.StatusUnprocessableEntity,
		`{"deviceId":"n7","kind":"trash","items":[{"placeId":"home","path":""}]}`:                                     http.StatusUnprocessableEntity,
		`{"deviceId":"n7","kind":"trash","items":[{"placeId":"home","path":"../b"}]}`:                                 http.StatusUnprocessableEntity,
	} {
		if response := b.post("/explorer/jobs", body); response.Code != status {
			t.Errorf("%s = %d %s, want %d", body, response.Code, response.Body, status)
		}
	}
	if len(b.asked) != 3 {
		t.Errorf("the device was asked %d times, want 3", len(b.asked))
	}
}

func TestEachChangeHasATitleInTheAuditLog(t *testing.T) {
	t.Parallel()
	actions := []string{nodelink.MethodExplorerMakeFolder, nodelink.MethodExplorerRename, nodelink.MethodExplorerAnswer, nodelink.MethodExplorerUndo, nodelink.MethodExplorerRetry, nodelink.MethodExplorerStop}
	kinds, _ := reflect.TypeFor[ExplorerJob]().FieldByName("Kind")
	for kind := range strings.SplitSeq(kinds.Tag.Get("enum"), ",") {
		actions = append(actions, nodelink.MethodExplorerStart+"."+kind)
	}
	for _, action := range actions {
		if audit.TitleOf(action).String() == action {
			t.Errorf("%s has no title in internal/audit/titles.go", action)
		}
	}
}

func TestAJobThatChangedIsToldWithoutAName(t *testing.T) {
	t.Parallel()
	b := newBench(t, nil)
	tell := b.service.LinkHandlers(desk)[nodelink.MethodExplorerJobChanged]
	if _, err := tell(t.Context(), json.RawMessage(`{"id":"j1","names":["Secret plans"]}`), nil); err != nil {
		t.Fatal(err)
	}
	want := []any{events.ExplorerJobData{DeviceID: desk, JobID: "j1"}}
	if got := b.fixture.Events.Data(); !reflect.DeepEqual(got, want) || b.fixture.Events.Published()[0] != events.ExplorerJobUpdated {
		t.Errorf("the devices hear %+v, want %+v", got, want)
	}
	for _, body := range []string{`{}`, `x`, `{"id":"` + strings.Repeat("a", 65) + `"}`} {
		if _, err := tell(t.Context(), json.RawMessage(body), nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s gives %v", body, err)
		}
	}
}

func TestAComputerWithoutTheExplorerIsToldToUpdate(t *testing.T) {
	t.Parallel()
	refusal := nodelink.Errorf(nodelink.CodeUnavailable, "the hub does not use explorer on this computer")
	b := newBench(t, map[string]any{nodelink.MethodExplorerPlaces: refusal})
	for says, capable := range map[string][]string{"Update tsynapse there": nil, "does not use explorer": {desk}} {
		b.fixture.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityExplorer: capable}
		response := coretest.Serve(t, b.service, coretest.Caller).Get("/explorer/places?deviceId=" + desk)
		if response.Code != http.StatusServiceUnavailable || !strings.Contains(response.Body.String(), says) {
			t.Errorf("answered %d %s, want %q", response.Code, response.Body, says)
		}
	}
}
