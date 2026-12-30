//go:build darwin || linux

package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (b *bench) built(folder string) {
	b.t.Helper()
	agenttest.Write(b.t, filepath.Join(folder, "node_modules", "CACHEDIR.TAG"), "Signature: 8a477f597d28d172789f06886806bc55\n")
	agenttest.Write(b.t, filepath.Join(folder, "node_modules", ".gitignore"), "*\n")
	agenttest.Write(b.t, filepath.Join(folder, "node_modules", "a.js"), strings.Repeat("a", 1<<20))
	b.letRest(folder)
}

func (b *bench) buildsOf(folder string) (builds []nodelink.AgentBuild) {
	b.t.Helper()
	until.True(b.t, "the worktree is weighed", func() bool {
		for _, worktree := range b.leftovers().Worktrees {
			if worktree.Folder == folder && worktree.SizeBytes != nil {
				builds = worktree.Builds
				return true
			}
		}
		return false
	})
	return builds
}

func (b *bench) clearBuilds(folder string, builds ...string) (nodelink.AgentBuildsCleared, error) {
	b.t.Helper()
	var cleared nodelink.AgentBuildsCleared
	err := b.call(nodelink.MethodAgentClearBuilds, nodelink.AgentBuildsToClear{Folder: folder, Builds: builds}, &cleared)
	return cleared, err
}

func TestBuildsAreShownAndGoOnRequest(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.published()
	_, place := b.finished(folder)
	b.built(place.Directory)
	builds := b.buildsOf(place.Directory)
	if len(builds) != 1 || builds[0].Folder != "node_modules" || builds[0].SizeBytes < 1<<20 {
		t.Fatalf("the builds are %+v", builds)
	}
	cleared, err := b.clearBuilds(place.Directory, "node_modules", "node_modules")
	if err != nil || cleared.SizeBytes != builds[0].SizeBytes {
		t.Fatalf("free are %+v, %v", cleared, err)
	}
	if isThere(filepath.Join(place.Directory, "node_modules")) || !isThere(filepath.Join(place.Directory, "a.txt")) {
		t.Fatal("the build is still there, or a file of the project is not")
	}
	if left := b.buildsOf(place.Directory); len(left) != 0 {
		t.Fatalf("afterwards the builds are %+v", left)
	}
	if _, err := b.clearBuilds(place.Directory, "node_modules"); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("a build that is gone gives %v", err)
	}
}

func TestBuildsStayWhereAnAgentWorks(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(claudeName, b.published(), "say apple")
	place := b.apart(request)
	b.waitForState(request.SessionID, stateIdle)
	b.built(place.Directory)
	if _, err := b.clearBuilds(place.Directory, "node_modules"); err == nil || !strings.Contains(err.Error(), "an agent is working there") {
		t.Fatalf("the answer is %v", err)
	}
	if !isThere(filepath.Join(place.Directory, "node_modules", "a.js")) {
		t.Fatal("the build is gone")
	}
}

func TestBuildsOfTheRepositoryItselfAndOutsideStay(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.published()
	outside := filepath.Join(b.computer.Home, "outside")
	b.computer.Git(folder, "worktree", "add", "-q", "-b", "outside", outside)
	for _, one := range []string{folder, outside} {
		b.built(one)
		if _, err := b.clearBuilds(one, "node_modules"); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s gives %v", one, err)
		}
		if _, err := os.Stat(filepath.Join(one, "node_modules", "a.js")); err != nil {
			t.Error(err)
		}
	}
	if _, err := b.clearBuilds(folder); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Errorf("no build gives %v", err)
	}
}
