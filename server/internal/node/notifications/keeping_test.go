package notifications

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func keptIn(t *testing.T, folder string) (*Executor, *logs) {
	t.Helper()
	executor, written := loggedExecutor(&scriptedSource{})
	executor.folder = func() (string, error) { return folder, nil }
	if err := executor.Available(t.Context()); err != nil {
		t.Fatal(err)
	}
	return executor, written
}

func fileOf(folder string) string { return filepath.Join(folder, spoolName) }

func wantNoFile(t *testing.T, folder string) {
	t.Helper()
	if _, err := os.Stat(fileOf(folder)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a file is there: %v", err)
	}
}

func contentOfFile(t *testing.T, folder string) string {
	t.Helper()
	content, err := os.ReadFile(fileOf(folder))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestWhatTheHubHasNotConfirmedSurvivesAShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		folder := filepath.Join(t.TempDir(), "tsynapse", "notifications")
		posted := time.Now()
		before, _ := keptIn(t, folder)
		before.accept(message("one"))
		before.accept(message("two"))
		before.Close()
		before.accept(message("while closing"))

		pass(3 * 24 * time.Hour)
		after, _ := keptIn(t, folder)
		after.accept(message("three"))
		hub := &batchHub{device: "hub1"}
		defer after.joined(t, hub)()
		hub.wantStored(t, "one", "two", "while closing", "three")
		if first := hub.batches[0].Items[0].Content; !first.PostedAt.Equal(posted) || first.Body != "code 123456" {
			t.Fatalf("sent %+v, posted at %s", first, posted)
		}
		wantNoFile(t, folder)
	})
}

func TestARestartBetweenSendingAndTheAnswerSendsNothingTwice(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		folder := t.TempDir()
		hub := &batchHub{}
		before, _ := keptIn(t, folder)
		before.accept(message("one"))
		before.accept(message("two"))
		before.outbox.saveNow()
		hub.settle(before.outbox.batch(mostInBatch))

		after, _ := keptIn(t, folder)
		after.accept(message("three"))
		defer after.joined(t, hub)()
		hub.wantStored(t, "one", "two", "three")
	})
}

func TestNothingIsWrittenWhileTheLinkWorks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		folder := filepath.Join(t.TempDir(), "notifications")
		executor, _ := keptIn(t, folder)
		stop := executor.watching(t)
		defer stop()
		defer executor.joined(t, &batchHub{})()
		for range 30 {
			executor.accept(message(time.Now().String()))
			pass(time.Second)
		}
		if _, err := os.Stat(folder); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("the folder was made: %v", err)
		}
	})
}

func TestWithoutTheHubEverythingIsOnTheDiskAfterAMoment(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		folder := t.TempDir()
		executor, _ := keptIn(t, folder)
		stop := executor.watching(t)
		executor.accept(message("one"))
		pass(saveAfter - time.Second)
		wantNoFile(t, folder)
		executor.accept(message("two"))
		pass(2*saveAfter + time.Second)
		if lines := strings.Count(contentOfFile(t, folder), "\n"); lines != 2 {
			t.Fatalf("%d lines are on the disk", lines)
		}
		after, _ := keptIn(t, folder)
		stop()
		if got := titles(after.outbox); !slices.Equal(got, []string{"one", "two"}) {
			t.Fatalf("a crash left %q", got)
		}
	})
}

func TestTheFileIsForTheOwnerOnly(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "notifications")
	executor, _ := keptIn(t, folder)
	executor.accept(message("one"))
	executor.Close()
	if runtime.GOOS == "windows" {
		if strings.Contains(contentOfFile(t, folder), "123456") {
			t.Fatal("the text is not encrypted")
		}
		return
	}
	for path, want := range map[string]fs.FileMode{folder: 0o700, fileOf(folder): 0o600} {
		details, err := os.Stat(path)
		if err != nil || details.Mode().Perm() != want {
			t.Fatalf("%s has the rights %v, %v", path, details.Mode().Perm(), err)
		}
	}
}

func TestATornLineLosesOnlyItself(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		folder := t.TempDir()
		before, _ := keptIn(t, folder)
		before.accept(message("one"))
		before.accept(message("two"))
		before.Close()
		whole := contentOfFile(t, folder)
		first, second, _ := strings.Cut(whole, "\n")
		if err := os.WriteFile(fileOf(folder), []byte(first+"\nnonsense\n"+second[:len(second)/2]), 0o600); err != nil {
			t.Fatal(err)
		}
		after, _ := keptIn(t, folder)
		after.accept(message("three"))
		after.Close()
		again, _ := keptIn(t, folder)
		if got := titles(again.outbox); !slices.Equal(got, []string{"one", "three"}) {
			t.Fatalf("kept %q", got)
		}
	})
}

func TestTextForOneHubDoesNotReachAnother(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		folder := t.TempDir()
		before, _ := keptIn(t, folder)
		before.joined(t, &batchHub{device: "hub1"})()
		before.accept(message("for the first hub"))
		before.Close()

		after, _ := keptIn(t, folder)
		other := &batchHub{device: "hub2"}
		unlink := after.joined(t, other)
		other.wantStored(t)
		wantNoFile(t, folder)
		after.accept(message("for the second hub"))
		synctest.Wait()
		unlink()
		other.wantStored(t, "for the second hub")
	})
}

func TestAnInterruptedDeliveryLeavesTheRestOnTheDisk(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		folder := t.TempDir()
		before, _ := keptIn(t, folder)
		want := collect(before, 250)
		before.outbox.saveNow()
		hub := &batchHub{}
		hub.take = func(context.Context, nodelink.MirrorBatch) error {
			if len(hub.sizes()) > 1 {
				return nodelink.ErrDisconnected
			}
			return nil
		}
		before.joined(t, hub)()
		hub.take = nil
		after, _ := keptIn(t, folder)
		defer after.joined(t, hub)()
		hub.wantStored(t, want...)
		wantNoFile(t, folder)
	})
}

func TestADiskThatRefusesKeepsEverythingInMemory(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		blocked := filepath.Join(t.TempDir(), "notifications")
		if err := os.WriteFile(blocked, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		executor, written := keptIn(t, blocked)
		stop := executor.watching(t)
		defer stop()
		executor.accept(message("one"))
		pass(time.Hour)
		if logged := strings.Count(written.String(), "only in memory"); logged != 1 {
			t.Fatalf("said it %d times: %s", logged, written)
		}
		hub := &batchHub{}
		defer executor.joined(t, hub)()
		hub.wantStored(t, "one")
		if err := os.Remove(blocked); err != nil {
			t.Fatal(err)
		}
		hub.take = func(context.Context, nodelink.MirrorBatch) error { return nodelink.ErrDisconnected }
		executor.accept(message("two"))
		pass(time.Hour)
		if strings.Count(contentOfFile(t, blocked), "\n") != 1 {
			t.Fatal("the disk is not used again")
		}
	})
}

func TestAComputerThatStartsWithAWrongClockLosesNothing(t *testing.T) {
	folder := t.TempDir()
	before := newOutbox((&ownClock{value: noon}).now, nil)
	before.keepIn(folder)
	before.add(numbered(1))
	before.close()

	behind := &ownClock{value: noon.AddDate(-20, 0, 0)}
	after := newOutbox(behind.now, nil)
	after.keepIn(folder)
	after.expire()
	if got := titles(after); len(got) != 1 {
		t.Fatalf("kept %q", got)
	}
	behind.value = noon.Add(time.Hour)
	after.expire()
	if got := titles(after); len(got) != 1 {
		t.Fatalf("kept %q after the clock was set", got)
	}
}

func TestTheFileOfAComputerThatStoppedMirroringIsDeleted(t *testing.T) {
	folder := t.TempDir()
	executor, _ := keptIn(t, folder)
	executor.accept(message("one"))
	executor.Close()
	executor.SwitchedOff()
	wantNoFile(t, folder)
}

func TestTheFileOfAComputerThatCannotReadIsDeletedWhenItIsOld(t *testing.T) {
	folder := t.TempDir()
	executor, _ := keptIn(t, folder)
	executor.accept(message("one"))
	executor.Close()
	executor.missing = errors.New("no desktop")
	if err := executor.Available(t.Context()); err == nil {
		t.Fatal("it can read without a desktop")
	}
	contentOfFile(t, folder)
	long := time.Now().Add(-longestWait - time.Hour)
	if err := os.Chtimes(fileOf(folder), long, long); err != nil {
		t.Fatal(err)
	}
	if err := executor.Available(t.Context()); err == nil {
		t.Fatal("it can read without a desktop")
	}
	wantNoFile(t, folder)
}

func TestWhatWaitedInTheFolderOfTheNodeMovesToTheApp(t *testing.T) {
	ofTheNode, ofTheApp := t.TempDir(), filepath.Join(t.TempDir(), folderOfTheApp)
	for _, waited := range [][]string{{"three"}, {"one", "two"}, nil} {
		before, _ := keptIn(t, ofTheNode)
		for _, title := range waited {
			before.accept(message(title))
		}
		before.Close()
		if err := (&spool{folder: ofTheNode}).moveTo(&spool{folder: ofTheApp}); err != nil {
			t.Fatal(err)
		}
		wantNoFile(t, ofTheNode)
	}
	after, _ := keptIn(t, ofTheApp)
	if got := titles(after.outbox); !slices.Equal(got, []string{"one", "two", "three"}) {
		t.Fatalf("the app has %q", got)
	}
}

func TestSealedTextComesBack(t *testing.T) {
	t.Parallel()
	for _, text := range []string{"code 123456", strings.Repeat("ө", 40_000)} {
		sealed, err := seal([]byte(text))
		if err != nil {
			t.Fatal(err)
		}
		if opened, err := unseal(sealed); err != nil || string(opened) != text {
			t.Fatalf("%d bytes came back as %d: %v", len(text), len(opened), err)
		}
	}
}
