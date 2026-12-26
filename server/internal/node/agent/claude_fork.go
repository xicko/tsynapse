package agent

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	claudeForks = "--fork-session"
	claudeAt    = "--resume-session-at"

	claudeWithEarlierForks = "2.1.358"
)

func claudeForksWith(help, version string) forkAbility {
	canFork := hasOption(help, claudeForks)
	return forkAbility{newest: canFork, earlier: canFork && compareVersions(version, claudeWithEarlierForks) >= 0}
}

func (claude) opens(run run) []string {
	switch {
	case run.fork != nil && run.fork.Newest:
		return []string{"--resume", run.fork.Conversation, claudeForks}
	case run.fork != nil:
		return []string{"--resume", run.fork.Conversation, claudeForks, claudeAt, run.fork.At}
	case run.resumeToken != "":
		return []string{"--resume", run.resumeToken}
	case run.startsAnew:
		return []string{"--session-id", uuid.NewString()}
	default:
		return []string{"--session-id", run.sessionID}
	}
}

func (claude) remembers(_ context.Context, _, conversation string) (bool, error) {
	home, err := conversationHome(claudeName)
	if err != nil {
		return false, err
	}
	kept, err := fs.Glob(os.DirFS(filepath.Join(home, "projects")), "*/"+conversation+".jsonl")
	return len(kept) > 0, err
}

func (e claudeEvent) place() *nodelink.AgentAnswerPlace {
	if e.UUID == "" || e.SessionID == "" {
		return nil
	}
	return &nodelink.AgentAnswerPlace{Conversation: e.SessionID, At: e.UUID}
}
