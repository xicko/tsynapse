package agents

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type giving string

func (g *giving) WhyNotGiver(context.Context, identity.Caller) (string, error) {
	return string(*g), nil
}

func (b *bench) onGitHub(refusal string) (path string, mayGive *giving) {
	b.t.Helper()
	_, err := b.fixture.Dependencies.Database.Exec(b.t.Context(), "INSERT INTO nodes (id, name, version, os, arch, capabilities, connected_at) VALUES ('laptop', 'laptop', '1', 'linux', 'amd64', '{agent}', now())")
	if err != nil {
		b.t.Fatal(err)
	}
	gives := giving(refusal)
	b.service.UseGivers(&gives)
	return "/agent-projects/" + b.projectOnTwoComputers() + "/pull-requests/12", &gives
}

func (b *bench) lastAudit() coretest.AuditEntry {
	entries := b.fixture.Audit.Entries()
	return entries[len(entries)-1]
}

func TestNothingIsWrittenToGitHubBeforeItWasAllowed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	path, mayGive := b.onGitHub("only a phone or tablet can allow this")
	asked := b.answerWith(nodelink.MethodAgentCommentOnRequest, nodelink.AgentPullRequestDone{}, nil)
	comment := map[string]any{"nodeId": "laptop", "directory": "/laptop/app", "text": "Thanks"}
	coretest.WantStatus(t, b.phone.Post(path+"/comments", comment).Code, http.StatusForbidden)
	if last := b.lastAudit(); last.Action != commentAction || last.Outcome != core.Refused {
		t.Fatalf("the audit log ends with %+v", last)
	}

	allow := map[string]any{"allowed": true}
	refused := b.phone.Put("/agent-github-changes/laptop", allow)
	coretest.WantStatus(t, refused.Code, http.StatusForbidden)
	if told := coretest.Decode[huma.ErrorModel](t, refused.Body.Bytes()); !strings.HasPrefix(told.Detail, "only a phone") {
		t.Fatalf("a computer hears %q", told.Detail)
	}
	*mayGive = ""
	coretest.WantStatus(t, b.phone.Put("/agent-github-changes/laptop", allow).Code, http.StatusNoContent)
	coretest.WantStatus(t, b.phone.Put("/agent-github-changes/laptop", allow).Code, http.StatusNoContent)
	coretest.WantStatus(t, b.phone.Post(path+"/comments", comment).Code, http.StatusNoContent)
	if !slices.Equal(*asked, []any{nodelink.AgentCommentAsk{AgentPullRequestAsk: nodelink.AgentPullRequestAsk{Directory: "/laptop/app", Number: 12}, Body: "Thanks"}}) {
		t.Fatalf("the computer was asked %+v", *asked)
	}

	for name, body := range map[string]map[string]any{
		"another computer": {"nodeId": "studio", "directory": "/studio/app", "text": "Thanks"},
		"another folder":   {"nodeId": "laptop", "directory": "/laptop/other", "text": "Thanks"},
		"only spaces":      {"nodeId": "laptop", "directory": "/laptop/app", "text": " \n"},
	} {
		if code := b.phone.Post(path+"/comments", body).Code; code < 400 || code >= 500 {
			t.Errorf("%s gives %d", name, code)
		}
	}
	b.answerWith(nodelink.MethodAgentCommentOnRequest, nodelink.AgentPullRequestDone{Hindrance: "refused", Said: "The issue is locked"}, nil)
	locked := b.phone.Post(path+"/comments", comment)
	coretest.WantStatus(t, locked.Code, http.StatusConflict)
	if told := coretest.Decode[huma.ErrorModel](t, locked.Body.Bytes()); !strings.HasSuffix(told.Detail, "The issue is locked") {
		t.Fatalf("a refused comment says %q", told.Detail)
	}

	*mayGive = "only a phone or tablet can allow this"
	coretest.WantStatus(t, b.phone.Put("/agent-github-changes/laptop", map[string]any{"allowed": false}).Code, http.StatusNoContent)
	coretest.WantStatus(t, b.phone.Post(path+"/comments", comment).Code, http.StatusForbidden)
	if len(*asked) != 1 {
		t.Fatalf("the computer was asked %d times", len(*asked))
	}
}

func TestAMergeSaysWhatHeldItBack(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	path, _ := b.onGitHub("")
	coretest.WantStatus(t, b.phone.Put("/agent-github-changes/laptop", map[string]any{"allowed": true}).Code, http.StatusNoContent)
	merge := map[string]any{"nodeId": "laptop", "directory": "/laptop/app", "head": "abc", "method": "squash"}
	for name, one := range map[string]struct {
		answer  any
		failure error
		status  int
		wanted  AgentPullRequestDone
		outcome core.Outcome
	}{
		"it is merged":         {nodelink.AgentPullRequestDone{}, nil, http.StatusOK, AgentPullRequestDone{}, core.Succeeded},
		"somebody pushed":      {nodelink.AgentPullRequestDone{Hindrance: "moved"}, nil, http.StatusOK, AgentPullRequestDone{Hindrance: "moved"}, core.Refused},
		"GitHub said no":       {nodelink.AgentPullRequestDone{Hindrance: "of tomorrow", Said: "A check is missing"}, nil, http.StatusOK, AgentPullRequestDone{Hindrance: "refused", Said: "A check is missing"}, core.Refused},
		"GitHub was silent":    {nodelink.AgentPullRequestDone{Obstacle: "unreachable"}, nil, http.StatusBadGateway, AgentPullRequestDone{}, core.Failed},
		"the computer is away": {nil, nodelink.ErrDisconnected, http.StatusServiceUnavailable, AgentPullRequestDone{}, core.Failed},
	} {
		asked := b.answerWith(nodelink.MethodAgentMergePullRequest, one.answer, one.failure)
		response := b.phone.Post(path+"/merge", merge)
		if response.Code != one.status || response.Code == http.StatusOK && coretest.Decode[AgentPullRequestDone](t, response.Body.Bytes()) != one.wanted {
			t.Errorf("when %s, the phone received %d %s", name, response.Code, response.Body)
		}
		if last := b.lastAudit(); last.Action != mergeAction || last.Outcome != one.outcome || !strings.HasPrefix(last.Target, "laptop ") || !strings.HasSuffix(last.Target, "#12") {
			t.Errorf("when %s, the audit log ends with %+v", name, last)
		}
		if wanted := (nodelink.AgentMergeAsk{AgentPullRequestAsk: nodelink.AgentPullRequestAsk{Directory: "/laptop/app", Number: 12}, Head: "abc", Method: "squash"}); !slices.Equal(*asked, []any{wanted}) {
			t.Errorf("when %s, the computer was asked %+v", name, *asked)
		}
	}
}
