//go:build darwin || linux

package agent

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/node/executabletest"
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

func TestPushedWorkIsKnownUntilItChanges(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	b := startBench(t, nil)
	b.computer.Use()
	standIn := filepath.Join(b.computer.Home, "ssh")
	if err := executabletest.WriteFile(standIn, []byte("#!/bin/sh\nfor last; do :; done\nexec sh -c \"$last\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	agenttest.Write(t, filepath.Join(b.computer.Home, ".gitconfig"), "[credential]\n\thelper =\n[core]\n\tsshCommand = "+standIn+"\n[ssh]\n\tvariant = ssh\n")
	there := filepath.Join(b.computer.Home, "shop.git")
	b.computer.Git(b.computer.Home, "init", "-q", "--bare", there)
	folder := b.computer.Repository("shop", map[string]string{"a.txt": "one\n"})
	b.computer.Git(folder, "remote", "add", "origin", "git@example.com:"+there)
	agenttest.Write(t, filepath.Join(folder, "a.txt"), "two\n")
	agenttest.Write(t, filepath.Join(folder, ".env"), "NAME=value\n")
	listed := func() nodelink.AgentUnfinishedWork {
		t.Helper()
		b.executor.unpushed.forget()
		var found nodelink.AgentUnfinished
		if err := b.call(nodelink.MethodAgentUnfinished, struct{}{}, &found); err != nil || len(found.Work) != 1 {
			t.Fatalf("the work is %+v, %v", found, err)
		}
		return found.Work[0]
	}
	if work := listed(); work.PushedAs != "" {
		t.Fatalf("before the push the work is %+v", work)
	}
	asked := b.push(nodelink.AgentPushAsk{Folder: folder})
	if sent := b.push(nodelink.AgentPushAsk{Folder: folder, Seen: asked.Seal}); !sent.Pushed || sent.Branch != asked.Branch {
		t.Fatalf("the push answers %+v", sent)
	}
	if work := listed(); work.PushedAs != asked.Branch || work.LeftOut != 1 || *work.Files != 2 {
		t.Fatalf("after the push the work is %+v", work)
	}
	agenttest.Write(t, filepath.Join(folder, "a.txt"), "three\n")
	if work := listed(); work.PushedAs != "" {
		t.Fatalf("after another change the work is %+v", work)
	}
}

func TestAPushStaysInTheFoldersForAgents(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	if err := b.call(nodelink.MethodAgentPush, nodelink.AgentPushAsk{Folder: b.computer.Home}, nil); !nodelink.HasCode(err, nodelink.CodeForbidden) {
		t.Fatalf("outside of the folders it ends with %v", err)
	}
}
