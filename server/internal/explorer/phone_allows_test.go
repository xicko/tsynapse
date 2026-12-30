package explorer

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const phone = "nPHONE1CNTRL"

func atHost(host, text string) string { return strings.ReplaceAll(text, "HOST", host) }

func newGuarded(t *testing.T) (b *bench, computer humatest.TestAPI) {
	t.Helper()
	b = newBench(t, map[string]any{
		nodelink.MethodExplorerMakeFolder: nodelink.ExplorerEntry{}, nodelink.MethodExplorerRename: nodelink.ExplorerEntry{},
		nodelink.MethodExplorerStart: nodelink.ExplorerJob{}, nodelink.MethodExplorerJobs: nodelink.ExplorerJobs{}, nodelink.MethodExplorerAnswer: nodelink.ExplorerJob{}, nodelink.MethodExplorerUndo: nodelink.ExplorerJob{}, nodelink.MethodExplorerRetry: nodelink.ExplorerJob{},
		nodelink.MethodExplorerExpect: struct{}{}, nodelink.MethodExplorerStop: struct{}{}, nodelink.MethodExplorerForgetServer: struct{}{},
		nodelink.MethodExplorerKeepServer: nodelink.ExplorerPlace{}, nodelink.MethodExplorerCheckServer: nodelink.ExplorerServerCheck{State: "ready"},
		nodelink.MethodExplorerOpen:      nodelink.ExplorerOpened{Name: "id_ed25519", Version: "v1", IsPrivate: true},
		nodelink.MethodExplorerThumbnail: nodelink.ExplorerThumbnail{JPEG: []byte{0xFF, 0xD8, 0xFF}, IsPrivate: true},
		nodelink.MethodExplorerLook:      nodelink.ExplorerDetails{IsPrivate: true},
	})
	b.fixture.Consents.Phones = []string{phone}
	return b, coretest.Serve(t, b.service, coretest.Caller)
}

func send(api humatest.TestAPI, line string) *httptest.ResponseRecorder {
	parts := strings.SplitN(line, " ", 3)
	arguments := []any{"Idempotency-Key: made-up-key"}
	if len(parts) == 3 {
		arguments = append(arguments, "Content-Type: application/json", strings.NewReader(parts[2]))
	}
	return api.Do(parts[0], parts[1], arguments...)
}

func TestFilesOfAnotherComputerNeedThePhone(t *testing.T) {
	t.Parallel()
	changes := []string{
		`POST /explorer/folders {"at":{"deviceId":"HOST","placeId":"home","path":""},"name":"a"}`,
		`POST /explorer/expected-files {"to":{"deviceId":"HOST","placeId":"home","path":"a"},"keys":["made-up-key"]}`,
		`POST /explorer/renames {"at":{"deviceId":"HOST","placeId":"home","path":"a"},"name":"b"}`,
		`POST /explorer/jobs {"deviceId":"HOST","kind":"trash","items":[{"placeId":"home","path":"a"}]}`,
		`POST /explorer/jobs/j1/answers?deviceId=HOST {"whenThere":"replace"}`,
		`POST /explorer/jobs/j1/undo?deviceId=HOST`,
		`POST /explorer/jobs/j1/retry?deviceId=HOST`,
	}
	b, computer := newGuarded(t)
	for _, change := range changes {
		coretest.WantStatus(t, send(computer, atHost(desk, change)).Code, http.StatusForbidden)
		if answer := send(computer, atHost(coretest.Caller.DeviceID, change)); answer.Code >= http.StatusBadRequest {
			t.Errorf("%s on the own computer = %d %s", change, answer.Code, answer.Body)
		}
	}
	if asked := b.fixture.Consents.Asked(); len(asked) != len(changes) || asked[0].LastsFor != changesLast || asked[0].Subject != desk {
		t.Errorf("the phone was asked %+v", asked)
	}
	for _, open := range []string{
		`POST /explorer/jobs {"deviceId":"HOST","kind":"measure","items":[{"placeId":"home","path":"a"}]}`,
		`POST /explorer/jobs/j1/answers?deviceId=HOST {"whenThere":"skip"}`,
		`DELETE /explorer/jobs/j1?deviceId=HOST`,
		`DELETE /explorer/servers/server:a?deviceId=HOST`,
	} {
		if answer := send(computer, atHost(desk, open)); answer.Code >= http.StatusBadRequest {
			t.Errorf("%s = %d %s", open, answer.Code, answer.Body)
		}
	}
	b.fixture.Consents.Lasts = true
	for _, change := range changes {
		if answer := send(computer, atHost(desk, change)); answer.Code >= http.StatusBadRequest {
			t.Errorf("%s within the hour = %d %s", change, answer.Code, answer.Body)
		}
	}
}

func TestFilesOnAServerNeedThePhone(t *testing.T) {
	t.Parallel()
	b, computer := newGuarded(t)
	own := coretest.Caller.DeviceID
	for _, change := range []string{
		`POST /explorer/folders {"at":{"deviceId":"HOST","placeId":"server:a","path":""},"name":"a"}`,
		`POST /explorer/expected-files {"to":{"deviceId":"HOST","placeId":"server:a","path":""},"keys":["made-up-key"]}`,
		`POST /explorer/jobs {"deviceId":"HOST","kind":"delete","items":[{"placeId":"server:a","path":"a"}]}`,
		`POST /explorer/jobs {"deviceId":"HOST","kind":"delete","allIn":{"placeId":"server:a","path":"","mark":"m"}}`,
		`POST /explorer/jobs {"deviceId":"HOST","kind":"copy","items":[{"placeId":"home","path":"a"}],"to":{"deviceId":"HOST","placeId":"server:a","path":""}}`,
		`POST /explorer/servers {"deviceId":"HOST","server":"sftp","host":"attic"}`,
		`PATCH /explorer/servers/server:a?deviceId=HOST {"password":"other"}`,
		`PATCH /explorer/servers/server:a?deviceId=HOST {"trustFingerprint":"SHA256:other"}`,
	} {
		if answer := send(computer, atHost(own, change)); answer.Code != http.StatusForbidden {
			t.Errorf("%s = %d %s", change, answer.Code, answer.Body)
		}
	}
	b.asked = nil
	coretest.WantStatus(t, send(computer, atHost(own, `POST /explorer/server-checks {"deviceId":"HOST","server":"sftp","host":"attic"}`)).Code, http.StatusOK)
	coretest.WantStatus(t, send(computer, atHost(desk, `POST /explorer/server-checks {"deviceId":"HOST","placeId":"server:a"}`)).Code, http.StatusOK)
	coretest.WantStatus(t, send(computer, atHost(desk, `POST /explorer/server-checks {"deviceId":"HOST","server":"sftp","host":"attic"}`)).Code, http.StatusForbidden)
	if len(b.asked) != 2 {
		t.Errorf("the computers were asked %+v", b.asked)
	}
}

func TestOneYesCoversTheStepsToAServer(t *testing.T) {
	t.Parallel()
	b, computer := newGuarded(t)
	server := `"deviceId":"HOST","server":"sftp","host":"attic","login":"ada"`
	send(computer, atHost(desk, `POST /explorer/server-checks {`+server+`,"password":"first secret"}`))
	send(computer, atHost(desk, `POST /explorer/server-checks {`+server+`,"password":"second secret","trustFingerprint":"SHA256:a"}`))
	send(computer, atHost(desk, `POST /explorer/servers {`+server+`,"password":"second secret","trustFingerprint":"SHA256:a","name":"Attic"}`))
	asked := b.fixture.Consents.Asked()
	if len(asked) != 3 {
		t.Fatalf("the phone was asked %+v", asked)
	}
	for _, one := range asked {
		if !reflect.DeepEqual(one.Subject, asked[0].Subject) || strings.Contains(one.Detail, "secret") || !strings.Contains(one.Detail, "host: attic") {
			t.Errorf("the phone was asked %+v", one)
		}
	}
	send(computer, atHost(desk, `POST /explorer/server-checks {"deviceId":"HOST","placeId":"server:a","trustFingerprint":"SHA256:b"}`))
	send(computer, atHost(desk, `POST /explorer/server-checks {"deviceId":"HOST","placeId":"server:a","trustFingerprint":"SHA256:c"}`))
	if asked = b.fixture.Consents.Asked()[3:]; len(asked) != 2 || reflect.DeepEqual(asked[0].Subject, asked[1].Subject) || asked[0].Detail != "key: SHA256:b" {
		t.Errorf("another key of a server was asked as %+v", asked)
	}
}

func TestThePhoneReadsThatAServerIsNotEncrypted(t *testing.T) {
	t.Parallel()
	b, computer := newGuarded(t)
	for change, want := range map[string]string{
		`POST /explorer/servers {"deviceId":"HOST","server":"ftp","host":"attic","isEncrypted":false}`: "kind: ftp\nhost: attic\nwithout encryption",
		`POST /explorer/servers {"deviceId":"HOST","server":"ftp","host":"attic","isEncrypted":true}`:  "kind: ftp\nhost: attic",
		`PATCH /explorer/servers/server:a?deviceId=HOST {"isEncrypted":false}`:                         "without encryption",
	} {
		coretest.WantStatus(t, send(computer, atHost(desk, change)).Code, http.StatusForbidden)
		asked := b.fixture.Consents.Asked()
		if last := asked[len(asked)-1]; last.Detail != want {
			t.Errorf("%s showed %q, want %q", change, last.Detail, want)
		}
	}
}

func TestAKeyOfAnotherComputerNeedsThePhone(t *testing.T) {
	t.Parallel()
	b, computer := newGuarded(t)
	where := "?deviceId=HOST&placeId=home&path=.ssh/id_ed25519"
	statuses := func(api humatest.TestAPI, host string) (content, thumbnail int, details ExplorerDetails) {
		t.Helper()
		answer := api.Get(atHost(host, "/explorer/entry"+where))
		coretest.WantStatus(t, answer.Code, http.StatusOK)
		return api.Get(atHost(host, "/explorer/content"+where)).Code, api.Get(atHost(host, "/explorer/thumbnail"+where)).Code, coretest.Decode[ExplorerDetails](t, answer.Body.Bytes())
	}
	if content, thumbnail, details := statuses(computer, desk); content != http.StatusForbidden || thumbnail != http.StatusForbidden || !details.NeedsPhone {
		t.Errorf("a key of another computer = %d, %d, %+v", content, thumbnail, details)
	}
	if asked := b.fixture.Consents.Asked(); len(asked) != 0 {
		t.Errorf("a look asked the phone %+v", asked)
	}
	coretest.WantStatus(t, send(computer, atHost(desk, `POST /explorer/permissions {"deviceId":"HOST"}`)).Code, http.StatusForbidden)
	if asked := b.fixture.Consents.Asked(); len(asked) != 1 || asked[0].Subject != desk {
		t.Errorf("the button asked %+v", asked)
	}
	onPhone := coretest.Serve(t, b.service, identity.Caller{Login: coretest.Caller.Login, DeviceID: phone})
	for name, one := range map[string]struct {
		api  humatest.TestAPI
		host string
	}{"the own computer": {computer, coretest.Caller.DeviceID}, "the phone": {onPhone, desk}} {
		if content, thumbnail, details := statuses(one.api, one.host); content != http.StatusOK || thumbnail != http.StatusOK || details.NeedsPhone {
			t.Errorf("a key on %s = %d, %d, %+v", name, content, thumbnail, details)
		}
	}
}
