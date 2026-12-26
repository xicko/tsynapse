//go:build darwin || linux

package agent

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) askQuestion(prompt string) (id, folder string) {
	b.t.Helper()
	request := b.request(claudeName, "", prompt)
	request.Question = true
	var started nodelink.AgentStarted
	if err := b.call(nodelink.MethodAgentStartQuestion, request, &started); err != nil {
		b.t.Fatal(err)
	}
	b.waitForState(request.SessionID, stateIdle)
	return request.SessionID, started.Directory
}

func TestAQuestionWorksInAnEmptyFolderOfItsOwn(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id, folder := b.askQuestion("say yes")
	home, err := filepath.EvalSymlinks(b.executor.stateDirectory)
	if err != nil {
		t.Fatal(err)
	}
	if folder != filepath.Join(home, questionHome, id) {
		t.Fatalf("the question works in %s", folder)
	}
	if left, err := os.ReadDir(folder); err != nil || len(left) != 0 {
		t.Errorf("the folder holds %v, %v", left, err)
	}
	if directory := b.executor.find(id).directory; directory != folder {
		t.Errorf("the agent works in %s", directory)
	}
	if slices.Contains(b.executor.tracker.tracked(), id) {
		t.Error("the changes of a question are followed")
	}
	if found, err := b.executor.openDirectory(folder); err != nil || found != folder {
		t.Errorf("the files of a question cannot be found: %v", err)
	}
	for _, elsewhere := range []string{filepath.Dir(folder), b.executor.stateDirectory, filepath.Join(home, trackedFolder)} {
		if _, err := b.executor.openDirectory(elsewhere); err == nil {
			t.Errorf("%s can be opened", elsewhere)
		}
	}
	if err := b.call(nodelink.MethodAgentStart, b.request(claudeName, folder, "say no"), nil); !nodelink.HasCode(err, nodelink.CodeForbidden) {
		t.Errorf("a session began in the folder of a question: %v", err)
	}

	b.executor.Adapt(config.Node{AgentRoots: []string{b.computer.Folder("only here")}})
	b.say(id, "say more")
	b.waitFor(id, "another answer", func(event nodelink.AgentEvent) bool { return event.Kind == "message" && event.Text == "more" })

	b.end(id)
	if !slices.Contains(b.executor.followed(), id) || !exists(t, folder) {
		t.Fatal("the folder of a question went before its session")
	}
	if err := b.call(nodelink.MethodAgentGone, nodelink.AgentGone{SessionID: id}, nil); err != nil {
		t.Fatal(err)
	}
	if exists(t, folder) || slices.Contains(b.executor.followed(), id) {
		t.Error("the folder of a question stays after its session")
	}
}

func TestTheFolderOfAQuestionLeadsNowhereElse(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id, folder := b.askQuestion("say yes")
	b.end(id)
	if err := os.Remove(folder); err != nil {
		t.Fatal(err)
	}
	kept := filepath.Join(b.computer.Folder("elsewhere"), "kept.txt")
	if err := os.WriteFile(kept, []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Dir(kept), folder); err != nil {
		t.Fatal(err)
	}
	request := b.request(claudeName, "", "say no")
	request.SessionID, request.Question = id, true
	if err := b.call(nodelink.MethodAgentStartQuestion, request, nil); err == nil {
		t.Fatal("a question began in another folder")
	}
	if err := b.call(nodelink.MethodAgentGone, nodelink.AgentGone{SessionID: id}, nil); err != nil {
		t.Fatal(err)
	}
	if exists(t, folder) || !exists(t, kept) {
		t.Fatal("more or less than the link is gone")
	}
}
