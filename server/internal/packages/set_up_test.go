package packages

import (
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func chosen(manager string, packages ...map[string]any) map[string]any {
	return map[string]any{"lists": []any{map[string]any{"manager": manager, "packages": packages}}}
}

func (b *bench) install(answer func(asked nodelink.PackageLists) (any, error)) {
	b.fixture.Nodes.Handlers[nodelink.MethodPackageFile] = func(_ string, parameters any) (any, error) {
		asked, isList := parameters.(nodelink.PackageLists)
		if !isList {
			b.t.Fatalf("the node was asked with %T", parameters)
		}
		return answer(asked)
	}
}

func (b *bench) wantActions(want ...coretest.AuditEntry) {
	b.t.Helper()
	if got := b.fixture.Audit.Entries(); !slices.Equal(got, want) {
		b.t.Errorf("the audit log has %v, want %v", got, want)
	}
}

func TestAChosenListBecomesACommandOfTheComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	var told nodelink.PackageLists
	b.install(func(asked nodelink.PackageLists) (any, error) {
		told = asked
		return nodelink.PackageCommand{Command: "brew bundle install --file=Brewfile"}, nil
	})
	response := b.api.Post("/devices/"+desk+"/package-files", chosen("homebrew", map[string]any{"name": "firefox", "kind": "cask"}))
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if got := coretest.Decode[PackageFile](t, response.Body.Bytes()).Command; got != "brew bundle install --file=Brewfile" {
		t.Errorf("the command is %q", got)
	}
	want := nodelink.PackageLists{Lists: []nodelink.PackageList{{Manager: nodelink.ManagerHomebrew, Packages: []nodelink.Package{{Name: "firefox", Kind: nodelink.PackageCask}}}}}
	if !reflect.DeepEqual(told, want) {
		t.Errorf("the node was asked for %+v", told)
	}
	b.wantActions(coretest.AuditEntry{Action: setUpAction, Target: desk, Outcome: core.Succeeded})
}

func TestOnlyNamesReachAComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.install(func(nodelink.PackageLists) (any, error) {
		t.Error("the node was asked")
		return nodelink.PackageCommand{}, nil
	})
	for name, body := range map[string]map[string]any{
		"a line of Ruby":            chosen("homebrew", map[string]any{"name": "gh\"\nsystem \"id", "kind": "formula"}),
		"an option":                 chosen("apt", map[string]any{"name": "--yes"}),
		"a path":                    chosen("winget", map[string]any{"name": `C:\tool.exe`}),
		"an app without its number": chosen("app_store", map[string]any{"name": "Draw"}),
		"another manager":           chosen("pip", map[string]any{"name": "requests"}),
		"nothing":                   {"lists": []any{}},
	} {
		if code := b.api.Post("/devices/"+desk+"/package-files", body).Code; code != http.StatusUnprocessableEntity {
			t.Errorf("%s gets %d", name, code)
		}
	}
	b.wantActions()
}

func TestAComputerSaysWhatItLacks(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	body := chosen("homebrew", map[string]any{"name": "gh", "kind": "formula"})
	for want, reason := range map[string]error{
		"packages:no-manager": nodelink.Errorf(nodelink.CodeNotFound, "Homebrew is not installed on this computer"),
		"packages:older-node": nodelink.Errorf(nodelink.CodeUnknownMethod, "older"),
	} {
		b.install(func(nodelink.PackageLists) (any, error) { return nil, reason })
		response := b.api.Post("/devices/"+desk+"/package-files", body)
		coretest.WantStatus(t, response.Code, http.StatusConflict)
		if got := response.Body.String(); !strings.Contains(got, want) {
			t.Errorf("the answer is %s, want %s", got, want)
		}
	}
}

func TestTheListOfAComputerThatIsGoneStaysUntilItIsForgotten(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.told[desk] = apt("gh", "jq")
	b.read(http.StatusOK)
	remembered := func() []RememberedComputer {
		t.Helper()
		response := b.api.Get("/package-lists")
		coretest.WantStatus(t, response.Code, http.StatusOK)
		return coretest.Decode[RememberedComputers](t, response.Body.Bytes()).Items
	}
	b.fixture.Devices.Items = []core.Device{{ID: desk, Name: "n7.example.ts.net", OwnName: "Desk"}}
	want := RememberedComputer{DeviceID: desk, Name: "Desk", OS: "linux", Programs: 2, ReadAt: b.now}
	if got := remembered(); !reflect.DeepEqual(got, []RememberedComputer{want}) {
		t.Errorf("the hub remembers %+v, want %+v", got, want)
	}

	b.fixture.Devices.Items = nil
	want.Name, want.Gone = desk, true
	if got := remembered(); !reflect.DeepEqual(got, []RememberedComputer{want}) {
		t.Errorf("the hub remembers %+v, want %+v", got, want)
	}
	b.wantList("gh jq", b.now, "")

	coretest.WantStatus(t, b.api.Delete("/devices/"+desk+"/packages").Code, http.StatusNoContent)
	if got := remembered(); got == nil || len(got) > 0 {
		t.Errorf("the hub still remembers %+v", got)
	}
	coretest.WantStatus(t, b.api.Delete("/devices/"+desk+"/packages").Code, http.StatusNotFound)
	b.wantActions(coretest.AuditEntry{Action: forgetAction, Target: desk, Outcome: core.Succeeded})
}

func TestTheListOfASilentComputerStaysForAYear(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.told[attic] = apt("gh")
	look := func(after time.Duration, want int) {
		t.Helper()
		b.now = b.now.Add(after)
		b.service.readOldLists(t.Context())
		if kept := b.kept(attic); len(kept.Items) != want {
			t.Errorf("%s later the hub has %+v", after, kept)
		}
	}
	look(0, 1)
	b.fixture.Nodes.Capable = nil
	look(keptInSilence, 1)
	look(time.Second, 0)
}

func TestADeviceWithoutALoginSetsNothingUp(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	machine := coretest.Serve(t, b.service, identity.Caller{DeviceID: "n9", Tags: []string{"tag:server"}})
	body := chosen("apt", map[string]any{"name": "gh"})
	coretest.WantStatus(t, machine.Get("/package-lists").Code, http.StatusForbidden)
	coretest.WantStatus(t, machine.Delete("/devices/"+desk+"/packages").Code, http.StatusForbidden)
	coretest.WantStatus(t, machine.Post("/devices/"+desk+"/package-files", body).Code, http.StatusForbidden)
}
