//go:build darwin || linux

package agent

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const twoOpenOnGitHub = `{"data":{"repository":{"pullRequests":{"totalCount":7,"pageInfo":{"hasNextPage":true,"endCursor":"next-page"},"nodes":[
{"number":12,"title":"Fix the cart","url":"https://github.com/someone/shop/pull/12","state":"OPEN","isDraft":false,"reviewDecision":"APPROVED","mergeable":"CONFLICTING","baseRefName":"main","headRefName":"fix/cart","updatedAt":"2026-05-01T10:00:00Z","additions":20,"deletions":4,"author":{"login":"someone"},
"commits":{"nodes":[{"commit":{"statusCheckRollup":{"contexts":{"checkRunCountsByState":[{"state":"SUCCESS","count":3}],"statusContextCountsByState":[{"state":"FAILURE","count":1}]}}}}]}},
{"number":9,"title":"Try something","url":"https://github.com/someone/shop/pull/9","state":"OPEN","isDraft":true,"reviewDecision":null,"mergeable":"UNKNOWN","baseRefName":"main","headRefName":"try","updatedAt":"2026-04-01T10:00:00Z","additions":0,"deletions":0,"author":null,"commits":{"nodes":[{"commit":{"statusCheckRollup":null}}]}}]}}}}`

func (b *bench) pullRequestsOf(folder string) nodelink.AgentPullRequests {
	b.t.Helper()
	var found nodelink.AgentPullRequests
	if err := b.call(nodelink.MethodAgentPullRequests, nodelink.AgentPullRequestsAsk{Directory: folder, Limit: 30}, &found); err != nil {
		b.t.Fatal(err)
	}
	return found
}

func TestTheOpenPullRequestsOfARepository(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("shop", map[string]string{"a.txt": "one\n"})
	b.computer.Git(folder, "remote", "add", "origin", "https://someone:hidden-token@github.com/someone/shop.git")
	b.computer.GitHub(twoOpenOnGitHub, 0)
	wanted := nodelink.AgentPullRequests{Total: 7, Next: "next-page", Items: []nodelink.AgentOpenPullRequest{
		{
			AgentPullRequest: nodelink.AgentPullRequest{
				Number: 12, Title: "Fix the cart", URL: "https://github.com/someone/shop/pull/12", State: nodelink.PullRequestOpen,
				Conflicts: true, Review: nodelink.ReviewApproved, Base: "main", Passed: 3, Failed: 1,
			},
			Branch: "fix/cart", Author: "someone", ChangedAt: time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC), Added: 20, Removed: 4,
		},
		{
			AgentPullRequest: nodelink.AgentPullRequest{
				Number: 9, Title: "Try something", URL: "https://github.com/someone/shop/pull/9", State: nodelink.PullRequestOpen, Draft: true, Base: "main",
			},
			Branch: "try", ChangedAt: time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC),
		},
	}}
	if found := b.pullRequestsOf(folder); !reflect.DeepEqual(found, wanted) {
		t.Fatalf("the pull requests are %+v", found)
	}
	for _, private := range []string{"hidden-token", "Fix the cart"} {
		if strings.Contains(b.log.String(), private) {
			t.Errorf("the log has %q", private)
		}
	}
}

func TestWhyNoPullRequestsAreKnown(t *testing.T) {
	t.Parallel()
	for obstacle, prepare := range map[string]func(computer *agenttest.Computer) string{
		nodelink.ObstacleNoFolder:     func(c *agenttest.Computer) string { return c.Root + "/gone" },
		nodelink.ObstacleNoRepository: func(c *agenttest.Computer) string { return c.Folder("plain") },
		nodelink.PullRequestNoRemote:  func(c *agenttest.Computer) string { return cloneOf(c, "") },
		nodelink.PullRequestOtherHost: func(c *agenttest.Computer) string { return cloneOf(c, "git@git.example.com:a/b.git") },
		nodelink.PullRequestNoProgram: func(c *agenttest.Computer) string { return cloneOf(c, "git@github.com:a/b.git") },
		nodelink.PullRequestSignedOut: func(c *agenttest.Computer) string {
			c.GitHub("", 4)
			return cloneOf(c, "git@github.com:a/b.git")
		},
		nodelink.PullRequestNoAccess: func(c *agenttest.Computer) string {
			c.GitHub(`{"data":{"repository":null},"errors":[{"type":"NOT_FOUND"}]}`, 1)
			return cloneOf(c, "git@github.com:a/b.git")
		},
	} {
		t.Run(obstacle, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			if found := b.pullRequestsOf(prepare(b.computer)); found.Obstacle != obstacle || found.Items != nil {
				t.Fatalf("the pull requests are %+v", found)
			}
		})
	}
}

func cloneOf(computer *agenttest.Computer, remote string) string {
	folder := computer.Repository("shop", map[string]string{"a.txt": "one\n"})
	if remote != "" {
		computer.Git(folder, "remote", "add", "origin", remote)
	}
	return folder
}

func TestPullRequestsStayInsideTheFoldersOfAgents(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	err := b.call(nodelink.MethodAgentPullRequests, nodelink.AgentPullRequestsAsk{Directory: b.computer.Home, Limit: 30}, nil)
	if !nodelink.HasCode(err, nodelink.CodeForbidden) {
		t.Fatalf("a folder where no agent may work gives %v", err)
	}
	err = b.call(nodelink.MethodAgentPullRequests, nodelink.AgentPullRequestsAsk{Directory: b.computer.Root, Limit: nodelink.MostPullRequests + 1}, nil)
	if !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("too many at once give %v", err)
	}
}
