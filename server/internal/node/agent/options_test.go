//go:build darwin || linux

package agent

import (
	"context"
	"log/slog"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (e *Executor) isToldAfter(ctx context.Context, wait time.Duration, told offered) {
	e.versions.check(ctx, claudeName, func(context.Context) (string, error) {
		<-time.After(wait)
		return agenttest.ClaudeVersion, nil
	})
	e.models.check(ctx, claudeName+" "+agenttest.ClaudeVersion+" "+claudeName, func(context.Context) (offered, error) {
		<-time.After(2 * wait)
		return told, nil
	})
}

func TestAStartWaitsLongerForTheOptionsThanAListOfAgents(t *testing.T) {
	t.Parallel()
	everything := offered{auto: true, suggests: true}
	for name, test := range map[string]struct {
		each        time.Duration
		told        offered
		withoutAuto string
		suggests    bool
	}{
		"a busy computer":             {4 * time.Second, everything, "", true},
		"an old program":              {4 * time.Second, offered{}, nodelink.AgentProgramHasNoAuto, false},
		"a program without an answer": {time.Hour, everything, nodelink.AgentRefusesAuto, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				defer until.StillAfter(2 * test.each)
				executor := New(config.Node{}, slog.New(slog.DiscardHandler))
				executor.isToldAfter(t.Context(), test.each, test.told)
				began := time.Now()
				withoutAuto, suggests := executor.startsWith(t.Context(), claude{}, claudeName, nodelink.AgentStart{ApprovalPolicy: policyAuto, Suggests: true})
				if withoutAuto != test.withoutAuto || suggests != test.suggests {
					t.Errorf("no Auto because %q, and suggests %t", withoutAuto, suggests)
				}
				if waited := time.Since(began); waited > slowness*optionsPatience {
					t.Errorf("the start waited %s", waited)
				}
			})
		})
	}
}

func TestALateAnswerLeavesTheLastOneInForce(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		defer until.StillAfter(3 * time.Hour)
		executor := New(config.Node{}, slog.New(slog.DiscardHandler))
		request := nodelink.AgentStart{ApprovalPolicy: policyAuto, Suggests: true}
		executor.isToldAfter(t.Context(), time.Second, offered{auto: true, suggests: true})
		executor.startsWith(t.Context(), claude{}, claudeName, request)
		until.StillAfter(modelsLifetime)
		executor.isToldAfter(t.Context(), time.Hour, offered{})
		if withoutAuto, suggests := executor.startsWith(t.Context(), claude{}, claudeName, request); withoutAuto != "" || !suggests {
			t.Fatalf("after a late answer there is no Auto because %q, and it suggests %t", withoutAuto, suggests)
		}
	})
}
