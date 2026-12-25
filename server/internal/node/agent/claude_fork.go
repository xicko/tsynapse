package agent

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	claudeForks = "--fork-session"
	claudeAt    = "--resume-session-at"
)

var errOnlyNewest = errors.New("claude can only go on from its newest answer")

func (c claude) forksWith(help string) forkAbility {
	canFork := hasOption(help, claudeForks)
	return forkAbility{newest: canFork, earlier: canFork && c.forksEarlier}
}

func (c claude) opens(run run) ([]string, error) {
	switch {
	case run.fork != nil && run.fork.Newest:
		return []string{"--resume", run.fork.Conversation, claudeForks}, nil
	case run.fork != nil && c.forksEarlier:
		return []string{"--resume", run.fork.Conversation, claudeForks, claudeAt, run.fork.At}, nil
	case run.fork != nil:
		return nil, errOnlyNewest
	case run.resumeToken != "":
		return []string{"--resume", run.resumeToken}, nil
	case run.startsAnew:
		return []string{"--session-id", uuid.NewString()}, nil
	default:
		return []string{"--session-id", run.sessionID}, nil
	}
}

func (claude) remembers(_ context.Context, _, conversation string) (bool, error) {
	home := os.Getenv("CLAUDE_CONFIG_DIR")
	if home == "" {
		user, err := os.UserHomeDir()
		if err != nil {
			return false, fmt.Errorf("find the conversations of claude: %w", err)
		}
		home = filepath.Join(user, ".claude")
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
