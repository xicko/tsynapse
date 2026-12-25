package agent

import (
	"context"
	"os"
)

const codexWithForks = "0.179.0"

func codexForksWith(version string) forkAbility {
	canFork := compareVersions(version, codexWithForks) >= 0
	return forkAbility{newest: canFork, earlier: canFork}
}

func (r run) opensThread(params map[string]any) string {
	switch {
	case r.fork != nil:
		params["threadId"], params["excludeTurns"] = r.fork.Conversation, true
		if r.fork.At != "" {
			params["lastTurnId"] = r.fork.At
		}
		return "thread/fork"
	case r.resumeToken != "":
		params["threadId"], params["excludeTurns"] = r.resumeToken, true
		return "thread/resume"
	default:
		return "thread/start"
	}
}

func (codex) remembers(ctx context.Context, program, conversation string) (bool, error) {
	err := askCodex(ctx, program, os.TempDir(), "thread/read", map[string]any{"threadId": conversation}, &struct{}{})
	if agentRefused(err) {
		return false, nil
	}
	return err == nil, err
}
