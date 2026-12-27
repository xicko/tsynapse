//go:build darwin || linux

package agent

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) push(asked nodelink.AgentPushAsk) nodelink.AgentPush {
	b.t.Helper()
	var answer nodelink.AgentPush
	if err := b.call(nodelink.MethodAgentPush, asked, &answer); err != nil {
		b.t.Fatal(err)
	}
	return answer
}

func TestAPushAsksFirstAndSendsOnlyWhatWasSeen(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("shop", map[string]string{"a.txt": "one\n"})
	if answer := b.push(nodelink.AgentPushAsk{Folder: folder}); answer.Obstacle != nodelink.PushNoRemote {
		t.Fatalf("without a remote it answers %+v", answer)
	}
	b.computer.Git(folder, "remote", "add", "origin", "http://someone:hidden-token@127.0.0.1:1/shop.git")
	agenttest.Write(t, filepath.Join(folder, "a.txt"), "two\n")
	agenttest.Write(t, filepath.Join(folder, ".env"), "NAME=value\n")
	asked := b.push(nodelink.AgentPushAsk{Folder: folder})
	if asked.Obstacle != "" || asked.Pushed || asked.Address != "127.0.0.1/shop" || asked.Commits != 1 || !slices.Equal(asked.Files, []string{"a.txt"}) || asked.FileCount != 1 ||
		!slices.Equal(asked.Omitted, []nodelink.PushOmitted{{Path: ".env", Reason: nodelink.OmittedSecret}}) || !strings.HasPrefix(asked.Branch, "unfinished/main-") {
		t.Fatalf("the question is %+v", asked)
	}
	if sent := b.push(nodelink.AgentPushAsk{Folder: folder, Seen: asked.Seal}); sent.Pushed || sent.Obstacle != nodelink.PushUnreachable {
		t.Fatalf("the push answers %+v", sent)
	}
	agenttest.Write(t, filepath.Join(folder, "a.txt"), "three\n")
	if again := b.push(nodelink.AgentPushAsk{Folder: folder, Seen: asked.Seal}); again.Pushed || again.Obstacle != "" || again.Seal == asked.Seal {
		t.Fatalf("after another change it answers %+v", again)
	}
}

func TestAPushStaysInTheFoldersForAgents(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	if err := b.call(nodelink.MethodAgentPush, nodelink.AgentPushAsk{Folder: b.computer.Home}, nil); !nodelink.HasCode(err, nodelink.CodeForbidden) {
		t.Fatalf("outside of the folders it ends with %v", err)
	}
}
