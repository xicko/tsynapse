//go:build darwin || linux

package agent

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/github"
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

func TestLongWishesComeInParts(t *testing.T) {
	t.Parallel()
	at := func(minute int) time.Time { return time.Date(2026, 5, 1, 10, minute, 0, 0, time.UTC) }
	var apart, together []github.Wish
	for index := range 8 {
		apart = append(apart, github.Wish{Author: "writer", Body: strings.Repeat("a", 2*wishLimit), At: at(index)})
	}
	for range wishesLimit + 5 {
		together = append(together, github.Wish{Author: "writer", Body: strings.Repeat("b", wishLimit), At: at(9)})
	}
	if fitting := thatFit(apart); fitting != allWishLimit/wishLimit {
		t.Errorf("%d long comments fit", fitting)
	}
	if fitting := thatFit(append(apart[:1:1], together...)); fitting != 1 {
		t.Errorf("a part of a review was sent, %d in all", fitting)
	}
	if fitting := thatFit(together); fitting != len(together) {
		t.Errorf("of a long review %d comments fit", fitting)
	}
	sent := toWishes(together)
	letters := 0
	for _, one := range sent {
		letters += len(one.Body)
		if one.Body == "" || !one.Cut {
			t.Fatalf("a comment of a long review is %+v", one)
		}
	}
	if len(sent) != len(together) || letters > allWishLimit+len(sent)*len("…") {
		t.Fatalf("%d comments have %d letters", len(sent), letters)
	}
	if short := toWishes([]github.Wish{{Body: "Name it cart\r\n"}}); short[0].Cut || short[0].Body != "Name it cart" {
		t.Fatalf("a short comment is %+v", short[0])
	}
}

func TestTheNextPartBeginsAfterTheLastWish(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	var comments []string
	for minute := range wishesLimit + 1 {
		comments = append(comments, fmt.Sprintf(`{"author":{"__typename":"User","login":"writer"},"body":"No %d","createdAt":"2026-05-02T10:%02d:00Z"}`, minute, minute))
	}
	b.computer.GitHub(`{"permission":"admin",`+strings.TrimPrefix(strings.Replace(nothingSaid, `"comments":{"nodes":[]`, `"comments":{"nodes":[`+strings.Join(comments, ",")+`]`, 1), "{"), 0)
	ask := nodelink.AgentPullWishesAsk{AgentPullRequestAsk: nodelink.AgentPullRequestAsk{Directory: cloneOf(b.computer, "git@github.com:someone/shop.git"), Number: 12}, Branch: "fix/cart"}
	var found nodelink.AgentPullWishes
	if err := b.call(nodelink.MethodAgentPullWishes, ask, &found); err != nil || len(found.Items) != wishesLimit || !found.More || !found.Through.Equal(found.Items[wishesLimit-1].At) {
		t.Fatalf("there are %d comments through %s, %v", len(found.Items), found.Through, err)
	}
	ask.Since, found = found.Through, nodelink.AgentPullWishes{}
	if err := b.call(nodelink.MethodAgentPullWishes, ask, &found); err != nil || len(found.Items) != 1 || found.More || found.Items[0].Body != "No 20" {
		t.Fatalf("after them there is %+v, %v", found, err)
	}
}
