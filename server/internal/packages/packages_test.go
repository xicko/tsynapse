package packages

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	desk  = "n7"
	attic = "n8"
)

type bench struct {
	t       *testing.T
	service *Service
	api     humatest.TestAPI
	fixture *coretest.Fixture
	now     time.Time
	asked   []string
	told    map[string]nodelink.PackageLists
	refused map[string]error
}

func newBench(t *testing.T) *bench {
	t.Helper()
	database := databasetest.New(t)
	if _, err := database.Exec(t.Context(), "INSERT INTO nodes (id, name, version, os, arch, capabilities, connected_at) SELECT id, id, '1', 'linux', 'amd64', '{terminal}', now() FROM unnest($1::text[]) AS id", []string{desk, attic}); err != nil {
		t.Fatal(err)
	}
	b := &bench{t: t, fixture: coretest.New(database), now: time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC), told: map[string]nodelink.PackageLists{}, refused: map[string]error{}}
	b.fixture.Dependencies.Now = func() time.Time { return b.now }
	b.fixture.Devices.Items = []core.Device{{ID: desk}, {ID: attic}}
	b.fixture.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityTerminal: {desk, attic}}
	b.fixture.Nodes.Handlers[nodelink.MethodPackages] = func(nodeID string, _ any) (any, error) {
		b.asked = append(b.asked, nodeID)
		return b.told[nodeID], b.refused[nodeID]
	}
	b.service = New(b.fixture.Dependencies)
	b.api = coretest.Serve(t, b.service, coretest.Caller)
	return b
}

func apt(names ...string) nodelink.PackageLists {
	list := nodelink.PackageList{Manager: nodelink.ManagerAPT}
	for _, name := range names {
		list.Packages = append(list.Packages, nodelink.Package{Name: name})
	}
	return nodelink.PackageLists{Lists: []nodelink.PackageList{list}}
}

func (b *bench) kept(nodeID string) DevicePackages {
	b.t.Helper()
	response := b.api.Get("/devices/" + nodeID + "/packages")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[DevicePackages](b.t, response.Body.Bytes())
}

func (b *bench) read(status int) string {
	b.t.Helper()
	response := b.api.Post("/devices/" + desk + "/package-readings")
	coretest.WantStatus(b.t, response.Code, status)
	return response.Body.String()
}

func (b *bench) wantList(want string, readAt time.Time, problem string) {
	b.t.Helper()
	kept := b.kept(desk)
	if len(kept.Items) != 1 {
		b.t.Fatalf("the lists are %+v", kept.Items)
	}
	var names []string
	for _, entry := range kept.Items[0].Packages {
		names = append(names, entry.Name)
	}
	if list := kept.Items[0]; strings.Join(names, " ") != want || !list.ReadAt.Equal(readAt) || list.Problem != problem {
		b.t.Errorf("the list is %v of %s (%s)", names, list.ReadAt, list.Problem)
	}
}

func TestTheHubKeepsTheLastListThatIsGood(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	if kept := b.kept(desk); kept.ReadAt != nil || kept.Items == nil || len(kept.Items) > 0 {
		t.Errorf("a computer that was not asked has %+v", kept)
	}
	first := b.now
	b.told[desk] = apt("gh", "jq", "https://ada:secret@apt.example.com/tool")
	if body := b.read(http.StatusOK); strings.Contains(body, "secret") {
		t.Errorf("an address is in %s", body)
	}
	b.wantList("gh jq", first, "")

	b.now = b.now.Add(time.Hour)
	b.told[desk] = nodelink.PackageLists{Lists: []nodelink.PackageList{{Manager: nodelink.ManagerAPT, Problem: "apt did not say what is installed"}}}
	b.read(http.StatusOK)
	b.wantList("gh jq", first, "apt did not say what is installed")

	b.told[desk] = nodelink.PackageLists{}
	b.read(http.StatusOK)
	b.wantList("gh jq", first, isGone)

	b.now = first.Add(keptWhenGone)
	b.read(http.StatusOK)
	if kept := b.kept(desk); len(kept.Items) > 0 || kept.ReadAt == nil || !kept.ReadAt.Equal(b.now) {
		t.Errorf("after three months the lists are %+v", kept)
	}
	if entries, published := b.fixture.Audit.Entries(), b.fixture.Events.Published(); len(entries)+len(published) > 0 {
		t.Errorf("the names left %+v and %v", entries, published)
	}
}

func TestAComputerThatCannotAnswerLosesNothing(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	readAt := b.now
	b.told[desk] = apt("gh")
	b.read(http.StatusOK)
	for reason, status := range map[error]int{
		nodelink.ErrDisconnected:                             http.StatusServiceUnavailable,
		context.DeadlineExceeded:                             http.StatusGatewayTimeout,
		nodelink.Errorf(nodelink.CodeUnknownMethod, "older"): http.StatusConflict,
	} {
		b.refused[desk] = reason
		b.read(status)
		b.wantList("gh", readAt, "")
	}
}

func TestOldListsAreReadOnceAWeek(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.told[desk], b.told[attic] = apt("gh"), apt("jq")
	look := func(after time.Duration, want ...string) {
		t.Helper()
		b.now, b.asked = b.now.Add(after), nil
		b.service.readOldLists(t.Context())
		if !slices.Equal(b.asked, want) {
			t.Errorf("%s later %v were asked, not %v", after, b.asked, want)
		}
	}
	look(0, desk, attic)
	look(readAgain - time.Hour)
	look(time.Hour, desk, attic)

	b.refused[desk], b.refused[attic] = errors.New("winget hangs"), nodelink.ErrDisconnected
	look(readAgain, desk, attic)
	look(lookEvery, attic)
	delete(b.refused, attic)
	look(lookEvery, attic)
	look(tryAgain-2*lookEvery, desk)
}

func TestAManagerThatDidNotAnswerIsAskedAgainTheNextDay(t *testing.T) {
	t.Parallel()
	silent := nodelink.PackageLists{Lists: []nodelink.PackageList{{Manager: nodelink.ManagerWinget, Problem: "winget did not say what is installed"}}}
	partly := apt("gh")
	partly.Lists[0].Problem = "some were not read"
	cases := map[string]struct {
		first, second nodelink.PackageLists
		again         time.Duration
	}{
		"it never answered":          {silent, silent, tryAgain},
		"it answered before":         {apt("gh"), nodelink.PackageLists{Lists: []nodelink.PackageList{{Manager: nodelink.ManagerAPT, Problem: "apt did not answer"}}}, tryAgain},
		"it answered with a remark":  {partly, partly, readAgain},
		"it is gone from a computer": {apt("gh"), nodelink.PackageLists{}, readAgain},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.told[desk] = test.first
			b.read(http.StatusOK)
			b.now, b.told[desk] = b.now.Add(time.Hour), test.second
			b.read(http.StatusOK)
			b.now = b.now.Add(test.again - time.Minute)
			if fresh, err := b.service.freshOnes(t.Context()); err != nil || !slices.Contains(fresh, desk) {
				t.Errorf("the computer is asked again too early: %v, %v", fresh, err)
			}
			b.now = b.now.Add(time.Minute)
			if fresh, err := b.service.freshOnes(t.Context()); err != nil || slices.Contains(fresh, desk) {
				t.Errorf("the computer is not asked again: %v, %v", fresh, err)
			}
		})
	}
}

func TestAppsWithoutAManagerStandApart(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.now = b.now.Add(123456789)
	b.told[desk] = apt("gh")
	b.told[desk] = nodelink.PackageLists{Lists: append(b.told[desk].Lists, nodelink.PackageList{
		Manager:  nodelink.ManagerNone,
		Packages: []nodelink.Package{{Name: "Plan & Draw"}, {Name: "/Users/ada/Secret"}},
	})}
	answered := coretest.Decode[DevicePackages](t, []byte(b.read(http.StatusOK)))
	for when, programs := range map[string]DevicePackages{"at once": answered, "later": b.kept(desk)} {
		if len(programs.Items) != 1 || programs.Items[0].Manager != string(nodelink.ManagerAPT) {
			t.Errorf("%s the lists of managers are %+v", when, programs.Items)
		}
		if others := programs.Others; others == nil || !slices.Equal(others.Names, []string{"Plan & Draw"}) || !others.ReadAt.Equal(*programs.ReadAt) {
			t.Errorf("%s the other programs are %+v, read at %s", when, others, programs.ReadAt)
		}
	}
	remembered := coretest.Decode[RememberedComputers](t, b.api.Get("/package-lists").Body.Bytes())
	if len(remembered.Items) != 1 || remembered.Items[0].Programs != 1 {
		t.Errorf("the hub remembers %+v", remembered.Items)
	}

	b.told[desk] = nodelink.PackageLists{Lists: []nodelink.PackageList{}}
	b.read(http.StatusOK)
	if others := b.kept(desk).Others; others == nil || len(others.Names) != 1 || others.Problem != noneLeft {
		t.Errorf("after the last one is gone the other programs are %+v", others)
	}
}

func TestOnlyAPersonSeesThePrograms(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	coretest.WantStatus(t, b.api.Get("/devices/nobody/packages").Code, http.StatusNotFound)
	machine := coretest.Serve(t, b.service, identity.Caller{DeviceID: "n9", Tags: []string{"tag:server"}})
	statuses := map[string]int{
		"look": machine.Get("/devices/" + desk + "/packages").Code,
		"read": machine.Post("/devices/" + desk + "/package-readings").Code,
	}
	if want := map[string]int{"look": http.StatusForbidden, "read": http.StatusForbidden}; !maps.Equal(statuses, want) || len(b.asked) > 0 {
		t.Errorf("a device without a login gets %v and %v were asked", statuses, b.asked)
	}
}
