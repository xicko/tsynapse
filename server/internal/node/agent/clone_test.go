//go:build darwin || linux

package agent

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAProjectIsClonedOnlyWhereItMayBe(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	root, outside := b.computer.Root, t.TempDir()
	shop := b.computer.Repository("shop", map[string]string{"a.txt": "one\n"})
	for _, asked := range []struct{ address, folder, says string }{
		{"127.0.0.1/acme/garden", filepath.Join(outside, "garden"), "outside the folders where agents may work"},
		{"127.0.0.1/acme/garden", filepath.Join(root, ".ssh", "garden"), "cannot be called"},
		{"127.0.0.1/acme/garden", shop, "already"},
		{"127.0.0.1/acme/garden", filepath.Join(shop, "garden"), "would lie in the repository"},
		{"ann:secret@127.0.0.1/acme/garden", filepath.Join(root, "garden"), "is not the address of a repository"},
		{"127.0.0.1/acme/garden", filepath.Join(root, "work", "garden"), "127.0.0.1"},
	} {
		err := b.call(nodelink.MethodAgentClone, nodelink.AgentClone{Address: asked.address, Folder: asked.folder}, nil)
		if err == nil || !strings.Contains(err.Error(), asked.says) {
			t.Errorf("%s into %s says %v, want %q", asked.address, asked.folder, err, asked.says)
		}
	}
	if _, err := os.Lstat(filepath.Join(root, "work")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a failed clone leaves the folder that it made for it, %v", err)
	}
	if text, err := os.ReadFile(filepath.Join(shop, "a.txt")); err != nil || string(text) != "one\n" {
		t.Fatalf("the other repository has %q, %v", text, err)
	}
}

func TestAFailedCloneRemovesOnlyFoldersThatWereMadeForIt(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	root := b.computer.Root
	repository := b.computer.Repository("shop", map[string]string{"a.txt": "one\n"})
	if err := os.Mkdir(filepath.Join(root, "mine"), 0o750); err != nil {
		t.Fatal(err)
	}
	clone := func(folder string) {
		t.Helper()
		if err := b.call(nodelink.MethodAgentClone, nodelink.AgentClone{Address: "127.0.0.1/acme/garden", Folder: filepath.Join(root, folder)}, nil); err == nil {
			t.Errorf("%s was cloned from nowhere", folder)
		}
	}
	var clones sync.WaitGroup
	for _, folder := range []string{"mine/web/garden", "mine/web/shed", "mine/web/deep/pond", "shop/new/garden"} {
		clones.Go(func() { clone(folder) })
	}
	clones.Wait()
	if left, err := os.ReadDir(filepath.Join(root, "mine")); err != nil || len(left) != 0 {
		t.Errorf("the folder that was there has %v, %v", left, err)
	}
	if _, err := os.Lstat(filepath.Join(repository, "new")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a refused clone leaves a folder in a repository, %v", err)
	}
}

func TestAComputerIsAtWorkWhileItClones(t *testing.T) {
	t.Parallel()
	hasBegun, goesOn := make(chan struct{}), make(chan struct{})
	b := startBench(t, func(e *Executor) {
		e.locateGit = func(context.Context) (string, error) {
			close(hasBegun)
			<-goesOn
			return "", errNotInstalled
		}
	})
	ended := make(chan error)
	go func() {
		ended <- b.call(nodelink.MethodAgentClone, nodelink.AgentClone{Address: "example.com/acme/garden", Folder: filepath.Join(b.computer.Root, "garden")}, nil)
	}()
	<-hasBegun
	if busy, held, work := b.executor.Busy(), b.executor.Holds(), b.executor.Work(node.Asker{}); busy != clonesNow || held != clonesNow || len(work) != 1 || work[0] != (node.Work{What: "the clone of a project into garden"}) {
		t.Errorf("during a clone the computer is busy with %q, held by %q and would end %+v", busy, held, work)
	}
	close(goesOn)
	if err := <-ended; !nodelink.HasCode(err, nodelink.CodeNotFound) {
		t.Errorf("the clone says %v", err)
	}
	if busy, held, work := b.executor.Busy(), b.executor.Holds(), b.executor.Work(node.Asker{}); busy != "" || held != "" || len(work) != 0 {
		t.Errorf("after the clone the computer is busy with %q, held by %q and would end %+v", busy, held, work)
	}
}
