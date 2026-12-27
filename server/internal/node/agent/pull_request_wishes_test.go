//go:build darwin || linux

package agent

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const nothingSaid = `{"data":{"repository":{"pullRequest":{"comments":{"nodes":[]},"reviews":{"nodes":[]},"reviewThreads":{"nodes":[]}}}}}`

func TestARepairFindsTheFolderOfItsBranch(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.computer.GitHub(nothingSaid, 0)
	main := cloneOf(b.computer, "git@github.com:someone/shop.git")
	base := strings.TrimSpace(b.computer.Git(main, "branch", "--show-current"))
	since := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	ask := nodelink.AgentPullWishesAsk{AgentPullRequestAsk: nodelink.AgentPullRequestAsk{Directory: main, Number: 12}, Branch: "fix/cart", Base: base, Head: "abc", Since: since}
	want := func(when, folder, from string) {
		t.Helper()
		var found nodelink.AgentPullWishes
		if err := b.call(nodelink.MethodAgentPullWishes, ask, &found); err != nil || found.Folder != folder || found.From != from || !found.Through.Equal(since) {
			t.Fatalf("%s, there is %+v, %v", when, found, err)
		}
	}
	want("before the branch was fetched", "", base)

	b.computer.Git(main, "update-ref", "refs/remotes/origin/fix/cart", "HEAD")
	want("with the pushed branch", "", "origin/fix/cart")

	pushedFrom := filepath.Join(filepath.Dir(main), "pushed-from")
	b.computer.Git(main, "worktree", "add", "-q", "-b", "agent-1", pushedFrom)
	b.computer.Git(pushedFrom, "commit", "-q", "--allow-empty", "-m", "Repair")
	ask.Head = strings.TrimSpace(b.computer.Git(pushedFrom, "rev-parse", "HEAD"))
	want("with a worktree at its newest commit", pushedFrom, "origin/fix/cart")

	named := filepath.Join(filepath.Dir(main), "named")
	b.computer.Git(main, "worktree", "add", "-q", "-b", "fix/cart", named)
	want("with a worktree on its branch", named, "origin/fix/cart")

	outside := filepath.Join(b.computer.Home, "outside")
	b.computer.Git(main, "worktree", "move", named, outside)
	want("with the worktree out of reach", pushedFrom, "origin/fix/cart")

	ask.Branch = ""
	if err := b.call(nodelink.MethodAgentPullWishes, ask, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("a question about no branch gives %v", err)
	}
}

func TestLongWishesAreCut(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	comment := `{"author":{"__typename":"User","login":"writer"},"body":"` + strings.Repeat("a", 3*wishLimit) + `","createdAt":"2026-05-02T10:00:00Z"}`
	comments := strings.TrimSuffix(strings.Repeat(comment+",", wishesLimit+1), ",")
	b.computer.GitHub(`{"permission":"admin",`+strings.TrimPrefix(strings.Replace(nothingSaid, `"comments":{"nodes":[]`, `"comments":{"nodes":[`+comments+`]`, 1), "{"), 0)
	ask := nodelink.AgentPullWishesAsk{AgentPullRequestAsk: nodelink.AgentPullRequestAsk{Directory: cloneOf(b.computer, "git@github.com:someone/shop.git"), Number: 12}, Branch: "fix/cart"}
	var found nodelink.AgentPullWishes
	if err := b.call(nodelink.MethodAgentPullWishes, ask, &found); err != nil || len(found.Items) != wishesLimit {
		t.Fatalf("there are %d wishes, %v", len(found.Items), err)
	}
	all := 0
	for _, one := range found.Items {
		all += len(one.Body)
	}
	if first := len(found.Items[0].Body); first > wishLimit+len("…") || all > allWishLimit+wishesLimit*len("…") {
		t.Fatalf("the first has %d letters, all have %d", first, all)
	}
}
