//go:build unix

package folders

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func isRunning(process int) bool {
	return process > 0 && syscall.Kill(process, 0) == nil
}

func TestAFolderIsSetUpWithoutTellingAnybodyElse(t *testing.T) {
	b := newBench(t)
	personal := b.folder("Personal",
		nodelink.FolderPeer{Name: "attic", EngineID: otherID, Address: "127.0.0.9:22000"},
		nodelink.FolderPeer{Name: "broken", EngineID: "../../x"},
	)
	b.want(personal)
	now := b.engineHolds("Personal")
	if o := now.Options; o.GlobalAnnounceEnabled || o.LocalAnnounceEnabled || o.RelaysEnabled || o.NATEnabled || o.CrashReportingEnabled || o.UsageReports != -1 || o.AutoUpgradeIntervalH != 0 || len(o.ListenAddresses) != 1 {
		t.Fatalf("the engine has the options %+v", o)
	}
	if len(now.Devices) != 2 || now.Devices[1].ID != otherID || !slices.Equal(now.Devices[1].Addresses, []string{"tcp://127.0.0.9:22000"}) || !slices.Equal(now.Devices[1].AllowedNetworks, []string{"127.0.0.0/8"}) {
		t.Fatalf("the engine knows %+v", now.Devices)
	}
	folder := now.Folders[0]
	if folder.Path != filepath.Join(b.home, "Synced", "Personal") || folder.Paused || folder.Versioning.Type != "trashcan" || folder.Versioning.Params["cleanoutDays"] != "30" || !folder.FSWatcherEnabled || folder.FSWatcherDelayS != noticedAfter || len(folder.Devices) != 2 {
		t.Fatalf("the folder is %+v", folder)
	}
	b.until("the hub can be told", func() bool {
		report, isKnown := b.keeper.reported()
		return isKnown && report.EngineID == ownID && report.Port > 0 && report.Problem == "" && b.problemOf(personal) == ""
	})
	b.want(personal, b.folder("Letters"))
	if next := b.engineHolds("Personal", "Letters"); next.Process != now.Process || b.fetches.Load() != 1 {
		t.Fatalf("a second folder needed a new engine: %d, %d, fetched %d times", now.Process, next.Process, b.fetches.Load())
	}
	personal.Peers = nil
	b.want(personal)
	b.until("a computer that was taken out is no longer known", func() bool {
		now := b.engine()
		return now.IsReady && len(now.Folders) == 1 && len(now.Folders[0].Devices) == 1 && len(now.Devices) == 1 && now.Devices[0].ID == ownID
	})
}

func TestAPeerOutsideOfTheTailnetIsNeverCalled(t *testing.T) {
	t.Parallel()
	for _, address := range []string{"8.8.8.8:22000", "192.168.1.4:22000", "example.com:22000", "127.0.0.1:22000", ""} {
		if peer := tailnet().peer(otherID, "attic", address); !slices.Equal(peer.Addresses, []string{withoutDiscovery}) {
			t.Fatalf("%q is called at %v", address, peer.Addresses)
		}
	}
	if peer := tailnet().peer(otherID, "attic", "100.64.0.9:22000"); !slices.Equal(peer.Addresses, []string{"tcp://100.64.0.9:22000"}) {
		t.Fatalf("a computer of the tailnet is called at %v", peer.Addresses)
	}
}

func TestFilesOfAnotherTimeAreNotMixedInWithoutAYes(t *testing.T) {
	b := newBench(t)
	b.write("Synced/Personal/letter.txt", "mine")
	personal := b.folder("Personal")
	b.want(personal)
	b.until("the folder is refused", func() bool { return b.problemOf(personal) == errHoldsFiles.Error() })
	b.engineHolds()
	personal.MayHoldFiles = true
	b.want(personal)
	b.engineHolds("Personal")
}

func TestAFolderThatIsGoneIsNotMadeAgain(t *testing.T) {
	b := newBench(t)
	personal := b.folder("Personal")
	b.want(personal)
	b.engineHolds("Personal")
	b.end()
	for _, isEmpty := range []bool{false, true} {
		if err := os.RemoveAll(filepath.Join(b.home, "Synced")); err != nil {
			t.Fatal(err)
		}
		if isEmpty {
			if err := os.MkdirAll(filepath.Join(b.home, "Synced", "Personal"), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		b.start()
		b.until("the loss is told", func() bool { return b.problemOf(personal) == errGone.Error() })
		if now := b.engineHolds("Personal"); !now.Folders[0].Paused || b.has("Synced/Personal/.stfolder") {
			t.Fatalf("the folder came back empty: %+v", now.Folders[0])
		}
		b.end()
	}
	b.start()
}

func TestAFolderThatGoesAwayIsNoticedAndGoesOnWhenItIsBack(t *testing.T) {
	b := newBench(t)
	personal := b.folder("Personal")
	b.want(personal)
	b.engineHolds("Personal")
	b.until("the folder is told", func() bool { _, isTold := b.keeper.reported(); return isTold })
	b.engineSays(map[string]string{personal.ID: `{"state":"error","error":"no space left"}`})
	if b.onlyState(); b.problemOf(personal) != "" {
		t.Fatalf("a folder that is there is called %q", b.problemOf(personal))
	}

	here, away := filepath.Join(b.home, "Synced"), filepath.Join(b.home, "Elsewhere")
	if err := os.Rename(here, away); err != nil {
		t.Fatal(err)
	}
	b.engineSays(map[string]string{personal.ID: `{"state":"error","error":"folder path missing"}`})
	b.onlyState()
	b.until("the loss is told", func() bool { return b.problemOf(personal) == errGone.Error() })
	if err := os.Rename(away, here); err != nil {
		t.Fatal(err)
	}
	b.until("the folder goes on", func() bool { return b.problemOf(personal) == "" && !b.engine().Folders[0].Paused })
}

func TestADiskThatHangsHoldsNoAnswerUp(t *testing.T) {
	b := newBench(t)
	personal := b.folder("Personal")
	b.want(personal)
	b.engineHolds("Personal")
	b.end()

	var hangs atomic.Bool
	asked, goesOn := make(chan struct{}, 2), make(chan struct{})
	b.keeper.hasMark = func(full string) bool {
		if hangs.Load() {
			asked <- struct{}{}
			<-goesOn
			return false
		}
		return isMarked(full)
	}
	b.start()
	b.until("the engine can be asked", func() bool {
		told, err := b.keeper.states(t.Context())
		return err == nil && len(told.Folders) == 1
	})
	b.engineSays(map[string]string{personal.ID: `{"state":"error","error":"input/output error"}`})
	hangs.Store(true)
	for range 2 {
		if phase := b.onlyState().Phase; phase != nodelink.FolderFails {
			t.Fatalf("while its disk hangs the folder %q", phase)
		}
	}
	until.Received(t, asked)
	if err := os.RemoveAll(filepath.Join(b.home, "Synced", "Personal")); err != nil {
		t.Fatal(err)
	}
	hangs.Store(false)
	close(goesOn)
	b.until("the loss is told", func() bool { return b.problemOf(personal) == errGone.Error() })
	if len(asked) != 0 {
		t.Error("a disk that hangs was asked twice at once")
	}
}

func TestLettingGoOfAFolderLeavesItsFiles(t *testing.T) {
	b := newBench(t)
	personal, letters := b.folder("Personal"), b.folder("Letters")
	b.want(personal, letters)
	b.engineHolds("Personal", "Letters")
	b.write("Synced/Personal/letter.txt", "mine")
	b.write("Synced/Personal/.stfolder/syncthing-folder-abc.txt", "# This directory is a Syncthing folder marker.")
	b.want(letters)
	b.engineHolds("Letters")
	b.until("the marks are gone", func() bool { return !b.has("Synced/Personal/.stfolder") && !b.has("Synced/Personal/.stignore") })
	if !b.has("Synced/Personal/letter.txt") {
		t.Fatal("a file is gone")
	}
	process := b.engine().Process
	b.want()
	b.engineHolds()
	b.until("the engine ends", func() bool { return !isRunning(process) })
}

func TestAComputerThatComesBackBeginsAnew(t *testing.T) {
	b := newBench(t)
	personal := b.folder("Personal")
	b.want(personal)
	b.engineHolds("Personal")
	b.write("Synced/Personal/letter.txt", "mine")
	check := func(folderID string) nodelink.FolderPlace {
		return b.keeper.check(t.Context(), nodelink.FolderCheck{FolderID: folderID, Name: "Personal"})
	}
	if place := check(personal.ID); place.Refusal != "" || place.Files != 1 || place.FolderID != personal.ID || check("").Refusal != errOverlaps.Error() {
		t.Fatalf("a folder stands in its own way, or another one may lie there: %+v", place)
	}
	again := personal
	again.Joining = uuid.NewString()
	b.want(again)
	b.until("its own old files need a yes", func() bool { return b.problemOf(personal) == errHoldsFiles.Error() })
	if b.engineHolds(); b.has("Synced/Personal/.stfolder") {
		t.Fatal("the engine still knows the folder from before")
	}
	again.MayHoldFiles = true
	b.want(again)
	b.engineHolds("Personal")
	b.until("the folder is kept again", func() bool { return b.problemOf(personal) == "" && b.has("Synced/Personal/.stfolder") })
}

func TestNothingIsSyncedBeforeTheHubWasAsked(t *testing.T) {
	b := newBench(t)
	personal, letters := b.folder("Personal"), b.folder("Letters")
	b.want(personal, letters)
	b.engineHolds("Personal", "Letters")
	b.end()
	b.keeper.hubPatience = patience
	b.start()
	time.Sleep(300 * time.Millisecond)
	if starts, err := os.ReadFile(filepath.Join(b.keeper.base, homeName, startsName)); err != nil || len(starts) != 1 {
		t.Fatalf("the engine began with an old answer of the hub: %q, %v", starts, err)
	}
	b.want(letters)
	b.engineHolds("Letters")
}

func TestAfterADamagedListAFolderBeginsAnew(t *testing.T) {
	b := newBench(t)
	personal := b.folder("Personal")
	b.want(personal)
	b.engineHolds("Personal")
	b.write("Synced/Personal/letter.txt", "mine")
	b.end()
	b.write(filepath.Join(".config", baseName, stateName), "")
	b.start()
	b.want(personal)
	b.until("its own old files need a yes", func() bool { return b.problemOf(personal) == errHoldsFiles.Error() })
	if b.engineHolds(); b.has("Synced/Personal/.stfolder") || !b.has("Synced/Personal/letter.txt") {
		t.Fatal("the engine still knows the folder from before, or a file is gone")
	}
	personal.MayHoldFiles = true
	b.want(personal)
	b.engineHolds("Personal")
	b.until("the folder is kept again", func() bool { return b.problemOf(personal) == "" && b.has("Synced/Personal/.stfolder") })
}

func TestAnEngineThatDoesNotEndIsRemembered(t *testing.T) {
	t.Parallel()
	left := httptest.NewServer(http.HandlerFunc(func(answer http.ResponseWriter, request *http.Request) {
		if strings.HasSuffix(request.URL.Path, "/shutdown") {
			answer.WriteHeader(http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(answer).Encode(status{ID: ownID})
	}))
	defer left.Close()
	base := t.TempDir()
	path := filepath.Join(base, runningName)
	note, err := json.Marshal(client{Address: left.Listener.Addr().String(), Key: "key"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, note, 0o600); err != nil {
		t.Fatal(err)
	}
	isRemembered := func() bool {
		_, err := os.Stat(path)
		return err == nil
	}
	if err := endLeftover(t.Context(), base); !errors.Is(err, errStillRuns) || !isRemembered() {
		t.Fatalf("an engine that goes on is forgotten: %v", err)
	}
	left.Close()
	if err := endLeftover(t.Context(), base); err != nil || isRemembered() {
		t.Fatalf("an engine that is gone stands in the way: %v", err)
	}
}

func TestWithoutTrustTheEngineRestsAndForgetsNothing(t *testing.T) {
	b := newBench(t)
	personal := b.folder("Personal")
	b.want(personal)
	first := b.engineHolds("Personal")
	b.write("Synced/Personal/letter.txt", "mine")
	if err := b.keeper.rest(); err != nil {
		t.Fatal(err)
	}
	b.until("the engine ends", func() bool { return !isRunning(first.Process) })
	b.end()
	b.start()
	b.until("a new start rests, too", func() bool { report, isKnown := b.keeper.reported(); return isKnown && report.EngineID == "" })
	b.want(personal)
	b.until("it goes on with the files that it had", func() bool {
		now := b.engine()
		return now.Process != first.Process && now.IsReady && len(now.Folders) == 1 && b.problemOf(personal) == ""
	})
}

func TestAnEngineNeverRunsTwice(t *testing.T) {
	b := newBench(t)
	b.want(b.folder("Personal"))
	first := b.engineHolds("Personal")
	if err := syscall.Kill(first.Process, syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	b.until("an engine that died is started again", func() bool { now := b.engine(); return now.Process != first.Process && now.IsReady })
	second := b.engine()
	b.end()
	if isRunning(second.Process) {
		t.Fatal("the engine goes on without its node")
	}
	left, err := startEngine(t.Context(), filepath.Join(b.keeper.base, b.keeper.pin.file()), b.keeper.base)
	if err != nil {
		t.Fatal(err)
	}
	b.start()
	b.until("the one that a killed node left is ended", func() bool { return !isRunning(left.command.Process.Pid) })
	b.until("the new one works", func() bool { now := b.engine(); return now.IsReady && now.Process != left.command.Process.Pid })
}

func TestAnEngineThatWasLeftBehindEndsWithoutANewOne(t *testing.T) {
	for name, end := range map[string]func(b *bench) error{
		"nothing is left to keep": func(b *bench) error { return changeState(b, func(state *state) { state.Wanted = nil }) },
		"the computer rests":      func(b *bench) error { return changeState(b, func(state *state) { state.Rests = true }) },
		"folders are turned off": func(b *bench) error {
			New(config.Node{StateDir: filepath.Dir(b.keeper.base)}, b.keeper.logger).SwitchedOff()
			return nil
		},
		"tsyn is uninstalled": func(b *bench) error { return b.keeper.letGo(b.Context()) },
	} {
		t.Run(name, func(t *testing.T) {
			b := newBench(t)
			b.want(b.folder("Personal"))
			b.engineHolds("Personal")
			b.write("Synced/Personal/letter.txt", "mine")
			b.end()
			left, err := startEngine(t.Context(), filepath.Join(b.keeper.base, b.keeper.pin.file()), b.keeper.base)
			if err != nil {
				t.Fatal(err)
			}
			if err := end(b); err != nil {
				t.Fatal(err)
			}
			b.until("the engine that a killed node left is ended", left.hasEnded)
			if isMarked := b.has("Synced/Personal/.stfolder"); name == "tsyn is uninstalled" && isMarked || !b.has("Synced/Personal/letter.txt") {
				t.Fatalf("marked: %v, or a file is gone", isMarked)
			}
		})
	}
}

func changeState(b *bench, change func(state *state)) error {
	b.Helper()
	if err := b.keeper.open(); err != nil {
		return err
	}
	if err := errors.Join(b.keeper.change(change), b.keeper.root.Close()); err != nil {
		return err
	}
	b.start()
	return nil
}

func TestADamagedStateDoesNotStopANodeWithoutFolders(t *testing.T) {
	t.Parallel()
	settings := config.Node{StateDir: t.TempDir()}
	damaged := filepath.Join(settings.StateDir, baseName, stateName)
	if err := errors.Join(os.MkdirAll(filepath.Dir(damaged), 0o700), os.WriteFile(damaged, nil, 0o600)); err != nil {
		t.Fatal(err)
	}
	New(settings, slog.New(slog.DiscardHandler)).SwitchedOff()
}
