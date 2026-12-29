package folders

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	tower  = "nTOWER1CNTRL"
	laptop = "nLAPTOP1CNTRL"
	attic  = "nATTIC1CNTRL"

	towerEngine  = "AAAAAAA-AAAAAAA-AAAAAAA-AAAAAAA-AAAAAAA-AAAAAAA-AAAAAAA-AAAAAAA"
	laptopEngine = "BBBBBBB-BBBBBBB-BBBBBBB-BBBBBBB-BBBBBBB-BBBBBBB-BBBBBBB-BBBBBBB"
)

type bench struct {
	*testing.T

	fixture *coretest.Fixture
	service *Service
	api     humatest.TestAPI
	trust   *coretest.Trust
	places  map[string]nodelink.FolderPlace
	older   string

	mutex  sync.Mutex
	looked []string
}

func newBench(t *testing.T) *bench {
	t.Helper()
	t.Parallel()
	database := databasetest.New(t)
	b := &bench{T: t, fixture: coretest.New(database), trust: &coretest.Trust{}, places: map[string]nodelink.FolderPlace{}}
	for index, node := range []string{tower, laptop, attic} {
		if _, err := database.Exec(t.Context(), "INSERT INTO nodes (id, name, version, os, arch, capabilities, connected_at) VALUES ($1, $1, '1', 'linux', 'amd64', '{folders}', now())", node); err != nil {
			t.Fatal(err)
		}
		b.trust.Nodes = append(b.trust.Nodes, core.TrustedNode{ID: node, Name: node})
		b.fixture.Devices.Items = append(b.fixture.Devices.Items, core.Device{ID: node, Name: strings.ToLower(node), Address: netip.AddrFrom4([4]byte{100, 64, 0, byte(index + 1)})})
	}
	b.link(tower, laptop, attic)
	b.fixture.Nodes.Handlers = map[string]coretest.NodeHandler{
		nodelink.MethodFoldersCheck: func(nodeID string, parameters any) (any, error) {
			if !slices.Contains(b.fixture.Nodes.Capable[nodelink.CapabilityFolders], nodeID) {
				return nil, nodelink.ErrDisconnected
			}
			asked, _ := parameters.(nodelink.FolderCheck)
			place := b.places[nodeID]
			if nodeID != b.older {
				place.FolderID = asked.FolderID
			}
			if place.Path = asked.Path; place.Path == "" {
				place.Path = nodelink.UsualFolderPath(asked.Name)
			}
			return place, nil
		},
		nodelink.MethodFoldersLook: func(nodeID string, _ any) (any, error) {
			b.mutex.Lock()
			defer b.mutex.Unlock()
			b.looked = append(b.looked, nodeID)
			return struct{}{}, nil
		},
	}
	b.service = New(b.fixture.Dependencies)
	b.service.UseTrust(b.trust)
	b.api = coretest.Serve(t, b.service, coretest.Caller)
	return b
}

func (b *bench) link(nodeIDs ...string) {
	b.fixture.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityFolders: nodeIDs}
}

func (b *bench) toldToLook() []string {
	b.Helper()
	b.service.follow(b.Context())
	b.mutex.Lock()
	defer b.mutex.Unlock()
	looked := slices.Sorted(slices.Values(b.looked))
	b.looked = nil
	return looked
}

func (b *bench) wantLooks(nodeIDs ...string) {
	b.Helper()
	if looked := b.toldToLook(); !slices.Equal(looked, slices.Sorted(slices.Values(nodeIDs))) {
		b.Fatalf("told to look: %v, want %v", looked, nodeIDs)
	}
}

func on(nodeIDs ...string) []map[string]any {
	var computers []map[string]any
	for _, nodeID := range nodeIDs {
		computers = append(computers, map[string]any{"nodeId": nodeID})
	}
	return computers
}

func (b *bench) create(body map[string]any) Folder {
	b.Helper()
	response := b.api.Post("/folders", body)
	coretest.WantStatus(b.T, response.Code, http.StatusCreated)
	return coretest.Decode[Folder](b.T, response.Body.Bytes())
}

func (b *bench) change(folder Folder, body map[string]any) {
	b.Helper()
	coretest.WantStatus(b.T, b.api.Patch("/folders/"+folder.ID, body).Code, http.StatusOK)
}

func (b *bench) only() Folder {
	b.Helper()
	items := coretest.Decode[FolderList](b.T, b.api.Get("/folders").Body.Bytes()).Items
	if len(items) != 1 {
		b.Fatalf("the folders are %+v", items)
	}
	return items[0]
}

func (b *bench) wanted(nodeID string) []nodelink.WantedFolder {
	b.Helper()
	told, err := b.service.LinkHandlers(nodeID)[nodelink.MethodFoldersWanted](b.Context(), nil, nil)
	if err != nil {
		b.Fatal(err)
	}
	return told.(nodelink.FoldersWanted).Folders
}

func (b *bench) report(nodeID string, report nodelink.FoldersReport) error {
	b.Helper()
	body, err := json.Marshal(report)
	if err != nil {
		b.Fatal(err)
	}
	_, err = b.service.LinkHandlers(nodeID)[nodelink.MethodFoldersReport](b.Context(), body, nil)
	return err
}

func (b *bench) tells(nodeID, engineID string, port int, problem string) {
	b.Helper()
	report := nodelink.FoldersReport{EngineID: engineID, Port: port}
	for _, folder := range b.wanted(nodeID) {
		report.Folders = append(report.Folders, nodelink.FolderReport{ID: folder.ID, Joining: folder.Joining, Problem: problem})
	}
	if err := b.report(nodeID, report); err != nil {
		b.Fatal(err)
	}
}

func TestTheComputersOfAFolderLearnToFindEachOther(t *testing.T) {
	b := newBench(t)
	made := b.create(map[string]any{"name": " Personal ", "computers": on(tower, laptop)})
	if made.Name != "Personal" || len(made.Computers) != 2 || made.Computers[0].Path != "~/Synced/Personal" || made.Computers[0].Kept {
		t.Fatalf("the new folder is %+v", made)
	}
	b.wantLooks(tower, laptop)
	if folders := b.wanted(tower); len(folders) != 1 || folders[0].ID != made.ID || folders[0].MayHoldFiles || len(folders[0].Peers) != 0 {
		t.Fatalf("before anybody has an engine the tower shall hold %+v", folders)
	}
	b.tells(tower, towerEngine, 22000, "")
	b.wantLooks(laptop)
	b.tells(tower, towerEngine, 22000, "")
	b.wantLooks()
	peers := b.wanted(laptop)[0].Peers
	if want := (nodelink.FolderPeer{Name: strings.ToLower(tower), EngineID: towerEngine, Address: "100.64.0.1:22000"}); len(peers) != 1 || peers[0] != want {
		t.Fatalf("the laptop learns of %+v", peers)
	}
	b.tells(laptop, laptopEngine, 0, "the disk is\nfull")
	if peers := b.wanted(tower)[0].Peers; len(peers) != 1 || peers[0].Address != "" || peers[0].EngineID != laptopEngine {
		t.Fatalf("the tower learns of %+v", peers)
	}
	now := b.only()
	if !now.Computers[0].Kept || now.Computers[1].Kept || now.Computers[1].Problem != "the disk is full" {
		t.Fatalf("the computers are %+v", now.Computers)
	}
	if err := b.report(laptop, nodelink.FoldersReport{EngineID: "../../x"}); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("a made-up engine was taken: %v", err)
	}
	if len(b.wanted(attic)) != 0 || !slices.Contains(b.fixture.Events.Published(), events.FoldersUpdated) {
		t.Fatal("somebody else hears of the folder, or no app does")
	}
}

func TestFilesOfSeveralComputersComeTogetherOnlyAfterAYes(t *testing.T) {
	b := newBench(t)
	b.places[tower] = nodelink.FolderPlace{Files: 12, Bytes: 300}
	first := b.create(map[string]any{"name": "Letters", "computers": on(tower, laptop)})
	if !b.wanted(tower)[0].MayHoldFiles || b.wanted(laptop)[0].MayHoldFiles {
		t.Fatal("the one computer with files is not known as such")
	}
	b.places[attic] = nodelink.FolderPlace{Files: 3}
	refused := b.api.Patch("/folders/"+first.ID, map[string]any{"computers": on(tower, laptop, attic)})
	if refused.Code != http.StatusConflict || !strings.Contains(refused.Body.String(), joinKind) || !strings.Contains(refused.Body.String(), strings.ToLower(attic)) {
		t.Fatalf("%d %s", refused.Code, refused.Body)
	}
	b.change(first, map[string]any{"computers": on(tower, laptop, attic), "join": true})
	if !b.wanted(attic)[0].MayHoldFiles {
		t.Fatal("the yes did not reach the computer")
	}
	refused = b.api.Post("/folders", map[string]any{"name": "Bills", "computers": on(tower, attic)})
	if refused.Code != http.StatusConflict || !strings.Contains(refused.Body.String(), joinKind) {
		t.Fatalf("%d %s", refused.Code, refused.Body)
	}
}

func TestAComputerCanSayNoAndBeAway(t *testing.T) {
	b := newBench(t)
	b.places[laptop] = nodelink.FolderPlace{Refusal: "there is a Git repository in this folder"}
	body := map[string]any{"name": "Work", "computers": on(tower, laptop)}
	if refused := b.api.Post("/folders", body); refused.Code != http.StatusConflict || !strings.Contains(refused.Body.String(), "Git repository") {
		t.Fatalf("%d %s", refused.Code, refused.Body)
	}
	b.link(tower)
	checks := coretest.Decode[FolderCheckList](t, b.api.Post("/folder-checks", body).Body.Bytes()).Items
	if len(checks) != 2 || checks[0].Away || !checks[1].Away || checks[1].Path != "~/Synced/Work" {
		t.Fatalf("the checks are %+v", checks)
	}
	b.create(body)
	if b.wanted(laptop)[0].MayHoldFiles {
		t.Fatal("a computer that was not asked may mix its files in")
	}
	if again := b.api.Post("/folders", body); again.Code != http.StatusConflict {
		t.Fatalf("two folders lie at one place: %d %s", again.Code, again.Body)
	}
	twice := b.api.Post("/folders", map[string]any{"name": "Twice", "computers": on(tower, tower)})
	coretest.WantStatus(t, twice.Code, http.StatusUnprocessableEntity)
}

func TestAComputerThatComesBackJoinsAnew(t *testing.T) {
	b := newBench(t)
	folder := b.create(map[string]any{"name": "Personal", "computers": on(tower, laptop, attic)})
	b.tells(laptop, laptopEngine, 0, "")
	before := b.wanted(laptop)[0].Joining
	stays := b.wanted(tower)[0].Joining
	b.toldToLook()
	b.change(folder, map[string]any{"computers": on(tower, attic)})
	b.wantLooks(tower, laptop, attic)
	if len(b.wanted(laptop)) != 0 || len(b.wanted(tower)[0].Peers) != 0 {
		t.Fatal("the laptop still belongs to the folder")
	}
	b.change(folder, map[string]any{"computers": on(tower, attic, laptop), "name": "Ours"})
	now := b.wanted(laptop)
	if len(now) != 1 || now[0].Joining == before || now[0].Name != "Ours" || b.wanted(tower)[0].Joining != stays {
		t.Fatalf("the laptop comes back as %+v", now)
	}
	b.change(folder, map[string]any{"computers": []map[string]any{{"nodeId": tower}, {"nodeId": attic}, {"nodeId": laptop, "path": now[0].Path, "again": true}}})
	if anew := b.wanted(laptop); len(anew) != 1 || anew[0].Joining == now[0].Joining || anew[0].Path != now[0].Path || b.wanted(tower)[0].Joining != stays {
		t.Fatalf("the laptop begins anew as %+v", anew)
	}
	late := nodelink.FoldersReport{EngineID: laptopEngine, Folders: []nodelink.FolderReport{{ID: folder.ID, Joining: before}}}
	if err := b.report(laptop, late); err != nil || b.only().Computers[2].Kept {
		t.Fatalf("an old word counts for the new time: %v, %+v", err, b.only())
	}
	moved := on(tower, attic, laptop)
	moved[0]["path"] = "~/Ours"
	b.change(folder, map[string]any{"computers": moved})
	if now := b.wanted(tower)[0]; now.Joining == stays || now.Path != "~/Ours" {
		t.Fatalf("at another place the tower holds %+v", now)
	}
	coretest.WantStatus(t, b.api.Delete("/folders/"+folder.ID).Code, http.StatusNoContent)
	coretest.WantStatus(t, b.api.Delete("/folders/"+folder.ID).Code, http.StatusNotFound)
	b.wantLooks(tower, laptop, attic)
	if len(b.wanted(tower)) != 0 {
		t.Fatal("a removed folder is still wanted")
	}
}

func TestAnOlderComputerSaysWhyItCannotBeginAnew(t *testing.T) {
	b := newBench(t)
	folder := b.create(map[string]any{"name": "Personal", "computers": on(tower, laptop)})
	again := []map[string]any{{"nodeId": tower}, {"nodeId": laptop, "path": b.wanted(laptop)[0].Path, "again": true}}
	b.places[laptop] = nodelink.FolderPlace{Refusal: "it overlaps another folder"}
	for older, want := range map[string]string{"": "it overlaps another folder", laptop: "too old to add a folder again"} {
		b.older = older
		response := b.api.Patch("/folders/"+folder.ID, map[string]any{"computers": again})
		if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), want) {
			t.Fatalf("the page hears %d %s, want %q", response.Code, response.Body, want)
		}
	}
}

func TestOnlyAPersonSeesAndChangesFolders(t *testing.T) {
	b := newBench(t)
	folder := b.create(map[string]any{"name": "Personal", "computers": on(tower, laptop)})
	b.toldToLook()
	machine := coretest.Serve(t, b.service, identity.Caller{DeviceID: "nSERVER1CNTRL", Tags: []string{"tag:server"}})
	body := map[string]any{"name": "Other", "computers": on(tower, attic)}
	for name, response := range map[string]*httptest.ResponseRecorder{
		"list":   machine.Get("/folders"),
		"check":  machine.Post("/folder-checks", body),
		"create": machine.Post("/folders", body),
		"change": machine.Patch("/folders/"+folder.ID, body),
		"remove": machine.Delete("/folders/" + folder.ID),
	} {
		if response.Code != http.StatusForbidden || strings.Contains(response.Body.String(), "Personal") {
			t.Errorf("%s by a device without a login: %d %s", name, response.Code, response.Body)
		}
	}
	b.wantLooks()
	if left := b.only(); left.Name != "Personal" || len(left.Computers) != 2 {
		t.Fatalf("the folder is now %+v", left)
	}
}

func TestAComputerWithoutTrustIsLeftOut(t *testing.T) {
	b := newBench(t)
	b.create(map[string]any{"name": "Personal", "computers": on(tower, laptop)})
	b.tells(laptop, laptopEngine, 22000, "")
	b.service.NodeChanged(t.Context(), laptop, nil)
	b.toldToLook()
	b.trust.Nodes = slices.DeleteFunc(b.trust.Nodes, func(node core.TrustedNode) bool { return node.ID == laptop })
	b.link(tower, attic)
	b.service.NodeChanged(t.Context(), laptop, nil)
	b.wantLooks(tower)
	if len(b.wanted(tower)[0].Peers) != 0 || b.only().Computers[1].Problem != notTrusted {
		t.Fatalf("the tower still talks to %+v", b.wanted(tower)[0].Peers)
	}
	refused := b.api.Post("/folders", map[string]any{"name": "Other", "computers": on(tower, laptop)})
	if refused.Code != http.StatusConflict || !strings.Contains(refused.Body.String(), "Allow it first") {
		t.Fatalf("%d %s", refused.Code, refused.Body)
	}
}

func (b *bench) states() map[string]Verdict {
	b.Helper()
	response := b.api.Get("/folder-states")
	coretest.WantStatus(b.T, response.Code, http.StatusOK)
	states := map[string]Verdict{}
	for _, state := range coretest.Decode[FolderStateList](b.T, response.Body.Bytes()).Items {
		states[state.NodeID] = state.State
	}
	return states
}

func TestTheStateOfAFolderComesFromTheComputers(t *testing.T) {
	b := newBench(t)
	now := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	b.service.dependencies.Now = func() time.Time { return now }
	folder := b.create(map[string]any{"name": "Personal", "computers": on(tower, laptop, attic)})
	b.tells(tower, towerEngine, 22000, "")
	b.tells(laptop, laptopEngine, 22000, "")

	var asked atomic.Int32
	older, foreign := false, false
	b.fixture.Nodes.Handlers[nodelink.MethodFoldersState] = func(nodeID string, _ any) (any, error) {
		asked.Add(1)
		if older && nodeID == laptop {
			return nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "older")
		}
		other := map[string]string{tower: laptopEngine, laptop: towerEngine}[nodeID]
		state := nodelink.FolderState{ID: folder.ID, Phase: nodelink.FolderRests, Sequence: 3, Peers: []nodelink.FolderPeerState{{EngineID: other, IsLinked: true, Seen: 3}}}
		for _, wanted := range b.wanted(nodeID) {
			state.Joining = wanted.Joining
		}
		if foreign {
			state.Joining = folder.ID
		}
		return nodelink.FolderStates{Folders: []nodelink.FolderState{state}}, nil
	}
	want := func(why string, asks int32, states map[string]Verdict) {
		t.Helper()
		if got := b.states(); !maps.Equal(got, states) || asked.Swap(0) != asks {
			t.Fatalf("%s: the states are %v, want %v from %d questions", why, got, states, asks)
		}
	}
	want("a computer that holds nothing yet is left out", 2, map[string]Verdict{tower: InSync, laptop: InSync})
	want("the answer is asked for once", 0, map[string]Verdict{tower: InSync, laptop: InSync})
	now, older = now.Add(statesLastFor), true
	want("an older computer", 2, map[string]Verdict{tower: Untold, laptop: Untold})
	now, older, foreign = now.Add(statesLastFor), false, true
	want("an answer about an earlier joining", 2, map[string]Verdict{tower: Untold, laptop: Untold})
	now, foreign = now.Add(statesLastFor), false
	b.link(tower, attic)
	want("the other one is off", 1, map[string]Verdict{tower: Alone})
	b.link(tower, laptop, attic)
	now = now.Add(statesLastFor)
	b.tells(laptop, laptopEngine, 22000, "the folder is gone")
	want("the other one has a problem", 1, map[string]Verdict{tower: Alone})
}

func TestASyncedFolderNeedsThePhone(t *testing.T) {
	b := newBench(t)
	consents := b.fixture.Consents
	wantAsked := func(count int, detail string) {
		t.Helper()
		asked := consents.Asked()
		if len(asked) != count || asked[count-1].Detail != detail {
			t.Fatalf("the phone was asked for %+v", asked)
		}
	}
	letters := b.create(map[string]any{"name": "Letters", "computers": on(tower, laptop)})
	consents.Phones = []string{"nPHONE1CNTRL"}

	coretest.WantStatus(t, b.api.Post("/folders", map[string]any{"name": "Work", "computers": on(tower, laptop)}).Code, http.StatusForbidden)
	wantAsked(1, "ntower1cntrl: ~/Synced/Work\nnlaptop1cntrl: ~/Synced/Work")
	coretest.WantStatus(t, b.api.Patch("/folders/"+letters.ID, map[string]any{"computers": on(tower, laptop, attic)}).Code, http.StatusForbidden)
	wantAsked(2, "ntower1cntrl: ~/Synced/Letters\nnlaptop1cntrl: ~/Synced/Letters\nnattic1cntrl: ~/Synced/Letters")
	moved := []map[string]any{{"nodeId": tower}, {"nodeId": laptop, "path": "~/Pictures"}}
	coretest.WantStatus(t, b.api.Patch("/folders/"+letters.ID, map[string]any{"computers": moved}).Code, http.StatusForbidden)
	wantAsked(3, "ntower1cntrl: ~/Synced/Letters\nnlaptop1cntrl: ~/Pictures")
	if held := b.only(); len(held.Computers) != 2 {
		t.Fatalf("the folder changed without the phone: %+v", held)
	}

	b.change(letters, map[string]any{"name": "Post"})
	b.change(letters, map[string]any{"computers": []map[string]any{{"nodeId": tower}, {"nodeId": laptop, "path": "~/Synced/Letters", "again": true}}})
	b.change(letters, map[string]any{"computers": on(tower)})
	wantAsked(3, "ntower1cntrl: ~/Synced/Letters\nnlaptop1cntrl: ~/Pictures")
}

func TestAYesForOneFolderCountsForNoOther(t *testing.T) {
	b := newBench(t)
	at := func(folder string, nodeIDs ...string) []map[string]any {
		computers := on(nodeIDs...)
		for _, computer := range computers {
			computer["path"] = "~/" + folder
		}
		return computers
	}
	letters := b.create(map[string]any{"name": "Letters", "computers": at("Letters", tower, laptop)})
	taxes := b.create(map[string]any{"name": "Taxes", "computers": at("Taxes", tower, laptop)})
	b.fixture.Consents.Phones = []string{"nPHONE1CNTRL"}
	attics := map[string]any{"nodeId": attic, "path": "~/Letters"}

	coretest.WantStatus(t, b.api.Patch("/folders/"+letters.ID, map[string]any{"computers": append(at("Letters", tower, laptop), attics)}).Code, http.StatusForbidden)
	coretest.WantStatus(t, b.api.Patch("/folders/"+taxes.ID, map[string]any{"name": "Letters", "computers": append(at("Taxes", tower, laptop), attics)}).Code, http.StatusForbidden)

	asked := b.fixture.Consents.Asked()
	if len(asked) != 2 || reflect.DeepEqual(asked[0].Subject, asked[1].Subject) || !strings.Contains(asked[1].Detail, "~/Taxes") {
		t.Fatalf("the phone was asked for %+v", asked)
	}
}
