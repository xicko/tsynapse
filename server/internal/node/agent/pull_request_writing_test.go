//go:build darwin || linux

package agent

import (
	"reflect"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheProjectKnowsItsOwnWayToMerge(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		files map[string]string
		line  string
	}{
		"its runner is named":  {map[string]string{"package.json": `{"packageManager":"pnpm@12.0.0","scripts":{"merge":" node merge.mjs "}}`}, "pnpm run merge 12"},
		"its lock file tells":  {map[string]string{"package.json": `{"scripts":{"merge":"node merge.mjs"}}`, "yarn.lock": ""}, "yarn run merge 12"},
		"nothing tells":        {map[string]string{"package.json": `{"packageManager":"$(reboot)@1","scripts":{"merge":"node merge.mjs"}}`}, "npm run merge -- 12"},
		"it has no command":    {map[string]string{"package.json": `{"scripts":{"build":"make"}}`}, ""},
		"it cannot be read":    {map[string]string{"package.json": `{"scripts":[]}`}, ""},
		"it is something else": {map[string]string{"package.json/inside": ""}, ""},
	} {
		b := startBench(t, nil)
		folder := b.computer.Repository("shop", one.files)
		found := mergeCommandIn(folder, 12)
		switch {
		case one.line == "" && found != nil:
			t.Errorf("when %s, the command is %+v", name, found)
		case one.line != "" && !reflect.DeepEqual(found, &nodelink.AgentMergeCommand{Line: one.line, Script: "node merge.mjs", Directory: folder}):
			t.Errorf("when %s, the command is %+v", name, found)
		}
	}
}

func TestWhatHoldsAMergeBackIsAnAnswer(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	asked := nodelink.AgentPullRequestAsk{Directory: cloneOf(b.computer, "git@github.com:someone/shop.git"), Number: 12}
	b.computer.GitHub(`{"data":{"repository":{"viewerPermission":"ADMIN","pullRequest":{"state":"OPEN","headRefOid":"abc","mergeStateStatus":"BLOCKED"}}}}`, 0)
	var done nodelink.AgentPullRequestDone
	if err := b.call(nodelink.MethodAgentMergePullRequest, nodelink.AgentMergeAsk{AgentPullRequestAsk: asked, Head: "abc", Method: "merge"}, &done); err != nil || done.Hindrance != "blocked" {
		t.Errorf("a merge that a rule holds back gives %+v, %v", done, err)
	}
	b.computer.GitHub(`{"message":"The issue is locked","status":"403"}`, 1)
	if err := b.call(nodelink.MethodAgentCommentOnRequest, nodelink.AgentCommentAsk{AgentPullRequestAsk: asked, Body: "Thanks"}, &done); err != nil || done.Hindrance != "refused" || done.Said != "The issue is locked" {
		t.Errorf("a comment that GitHub refuses gives %+v, %v", done, err)
	}
	b.computer.GitHub(``, 4)
	done = nodelink.AgentPullRequestDone{}
	if err := b.call(nodelink.MethodAgentCommentOnRequest, nodelink.AgentCommentAsk{AgentPullRequestAsk: asked, Body: "Thanks"}, &done); err != nil || done.Obstacle != nodelink.PullRequestSignedOut {
		t.Errorf("without a login a comment gives %+v, %v", done, err)
	}
	for name, refused := range map[string]struct {
		method string
		ask    any
	}{
		"a merge in an unknown way":  {nodelink.MethodAgentMergePullRequest, nodelink.AgentMergeAsk{AgentPullRequestAsk: asked, Head: "abc", Method: "force"}},
		"a merge of nothing":         {nodelink.MethodAgentMergePullRequest, nodelink.AgentMergeAsk{AgentPullRequestAsk: asked, Method: "merge"}},
		"an empty comment":           {nodelink.MethodAgentCommentOnRequest, nodelink.AgentCommentAsk{AgentPullRequestAsk: asked, Body: " \n"}},
		"a comment without an end":   {nodelink.MethodAgentCommentOnRequest, nodelink.AgentCommentAsk{AgentPullRequestAsk: asked, Body: strings.Repeat("a", commentLimit+1)}},
		"a comment on no number yet": {nodelink.MethodAgentCommentOnRequest, nodelink.AgentCommentAsk{Body: "Thanks"}},
	} {
		if err := b.call(refused.method, refused.ask, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s gives %v", name, err)
		}
	}
}

func TestGitHubIsToldToMergeLaterAndToLeaveIt(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	asked := nodelink.AgentPullRequestAsk{Directory: cloneOf(b.computer, "git@github.com:someone/shop.git"), Number: 12}
	later := nodelink.AgentMergeAsk{AgentPullRequestAsk: asked, Head: "abc", Method: "squash"}
	b.computer.GitHub(`{"data":{"repository":{"viewerPermission":"WRITE","pullRequest":{"id":"PR_1","state":"OPEN","headRefOid":"abc","mergeStateStatus":"BLOCKED","viewerCanEnableAutoMerge":true}},"change":{}}}`, 0)
	for method, ask := range map[string]any{nodelink.MethodAgentMergeLater: later, nodelink.MethodAgentMergeNever: asked} {
		var done nodelink.AgentPullRequestDone
		if err := b.call(method, ask, &done); err != nil || done != (nodelink.AgentPullRequestDone{}) {
			t.Errorf("%s gives %+v, %v", method, done, err)
		}
	}
	later.Head = "old"
	var done nodelink.AgentPullRequestDone
	if err := b.call(nodelink.MethodAgentMergeLater, later, &done); err != nil || done.Hindrance != "moved" {
		t.Errorf("a merge of an older commit gives %+v, %v", done, err)
	}
}
