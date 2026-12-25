//go:build darwin || linux

package agent

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const openOnGitHub = `{"data":{"repository":{"owner":{"login":"someone"},"defaultBranchRef":{"name":"main"},"parent":null,"pullRequests":{"nodes":[
{"number":12,"title":"Fix the cart","url":"https://github.com/someone/shop/pull/12","state":"OPEN","isDraft":false,"reviewDecision":"CHANGES_REQUESTED","mergeable":"MERGEABLE","baseRefName":"main","headRepositoryOwner":{"login":"someone"},
"commits":{"nodes":[{"commit":{"statusCheckRollup":{"contexts":{"checkRunCountsByState":[{"state":"SUCCESS","count":3},{"state":"FAILURE","count":1},{"state":"QUEUED","count":2}],"statusContextCountsByState":[]}}}}]}}]}}}}`

func (b *bench) branchOf(folder string) nodelink.AgentBranchState {
	b.t.Helper()
	var found nodelink.AgentBranchState
	if err := b.call(nodelink.MethodAgentBranch, nodelink.AgentBranchAsk{Directory: folder}, &found); err != nil {
		b.t.Fatal(err)
	}
	return found
}

func TestABranchComesWithItsPullRequest(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("shop", map[string]string{"a.txt": "one\n", "in/b.txt": "one\n"})
	b.computer.Git(folder, "remote", "add", "origin", "https://someone:hidden-token@github.com/someone/shop.git")
	b.computer.Git(folder, "checkout", "-q", "-b", "fix")
	agenttest.Write(t, filepath.Join(folder, "a.txt"), "two\n")
	b.computer.GitHub(openOnGitHub, 0)
	one := int64(1)
	wanted := nodelink.AgentBranchState{
		Name: "fix", Main: "main", Uncommitted: &one, Unpushed: 1,
		PullRequest: &nodelink.AgentPullRequest{
			Number: 12, Title: "Fix the cart", URL: "https://github.com/someone/shop/pull/12", State: nodelink.PullRequestOpen,
			Review: nodelink.ReviewChangesWanted, Base: "main", Passed: 3, Failed: 1, Running: 2,
		},
	}
	if found := b.branchOf(filepath.Join(folder, "in")); !reflect.DeepEqual(found, wanted) {
		t.Fatalf("the branch is %+v with %+v", found, found.PullRequest)
	}
	for _, private := range []string{"hidden-token", "Fix the cart"} {
		if strings.Contains(b.log.String(), private) {
			t.Errorf("the log has %q", private)
		}
	}
}

func TestABranchIsShownWithoutItsPullRequest(t *testing.T) {
	t.Parallel()
	for reason, prepare := range map[string]func(computer *agenttest.Computer, folder string){
		nodelink.PullRequestNoRemote: func(*agenttest.Computer, string) {},
		nodelink.PullRequestOtherHost: func(c *agenttest.Computer, folder string) {
			c.Git(folder, "remote", "add", "origin", "git@git.example.com:a/b.git")
		},
		nodelink.PullRequestNoProgram: func(c *agenttest.Computer, folder string) {
			c.Git(folder, "remote", "add", "origin", "git@github.com:a/b.git")
		},
		nodelink.PullRequestSignedOut: func(c *agenttest.Computer, folder string) {
			c.Git(folder, "remote", "add", "origin", "git@github.com:a/b.git")
			c.GitHub("", 4)
		},
		nodelink.PullRequestUnreachable: func(c *agenttest.Computer, folder string) {
			c.Git(folder, "remote", "add", "origin", "git@github.com:a/b.git")
			c.GitHub("", 1)
		},
	} {
		t.Run(reason, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Repository("shop", map[string]string{"a.txt": "one\n"})
			prepare(b.computer, folder)
			if found := b.branchOf(folder); found.Name != "main" || found.Unknown != reason || found.PullRequest != nil || found.Uncommitted == nil {
				t.Fatalf("the branch is %+v", found)
			}
		})
	}
}

func TestWhereNoBranchCanBeShown(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.computer.Git(b.computer.Root, "init", "-q", "-b", "main", "empty")
	for folder, obstacle := range map[string]string{
		b.computer.Folder("plain"):              nodelink.ObstacleNoRepository,
		filepath.Join(b.computer.Root, "empty"): nodelink.ObstacleNoCommit,
		filepath.Join(b.computer.Root, "gone"):  nodelink.ObstacleNoFolder,
	} {
		if found := b.branchOf(folder); found.Obstacle != obstacle || found.Name != "" {
			t.Errorf("%s gives %+v", filepath.Base(folder), found)
		}
	}
	if err := b.call(nodelink.MethodAgentBranch, nodelink.AgentBranchAsk{Directory: b.computer.Home}, nil); !nodelink.HasCode(err, nodelink.CodeForbidden) {
		t.Fatalf("a folder where no agent may work gives %v", err)
	}
}

func TestARepositoryAboveTheFoldersOfAgentsStaysPrivate(t *testing.T) {
	t.Parallel()
	computer := agenttest.Install(t)
	outer := computer.Root
	inner := computer.Repository(".", map[string]string{"app/a.txt": "one\n"})
	computer.Root = filepath.Join(outer, "app")
	b := newBench(t, computer, nil)
	b.link()
	if found := b.branchOf(filepath.Join(inner, "app")); found.Obstacle != nodelink.ObstacleAbove {
		t.Fatalf("the branch is %+v", found)
	}
}
