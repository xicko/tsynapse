package tokens

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	conversationSuffix = ".jsonl"
	keptCallsSuffix    = ".jsonl.record"
	threadIDLength     = 36
)

func claudeFiles(ctx context.Context, home string, wanted nodelink.AgentConversation) ([]string, error) {
	conversations, err := fs.Glob(os.DirFS(home), path.Join("projects", "*", wanted.Conversation+conversationSuffix))
	if err != nil {
		return nil, err
	}
	var found []string
	for _, conversation := range conversations {
		main := filepath.Join(home, filepath.FromSlash(conversation))
		found = append(found, main)
		helpers := filepath.Join(strings.TrimSuffix(main, conversationSuffix), "subagents")
		err := look(ctx, helpers, func(file string) {
			if strings.HasSuffix(file, conversationSuffix) || strings.HasSuffix(file, keptCallsSuffix) {
				found = append(found, file)
			}
		})
		if err != nil {
			return nil, err
		}
	}
	return found, nil
}

func codexFiles(ctx context.Context, home string, wanted nodelink.AgentConversation) ([]string, error) {
	var found []string
	for _, folder := range []string{"sessions", "archived_sessions"} {
		err := look(ctx, filepath.Join(home, folder), func(file string) {
			name, isConversation := strings.CutSuffix(filepath.Base(file), conversationSuffix)
			name, _, _ = strings.Cut(name, "_")
			threadID := name[max(0, len(name)-threadIDLength):]
			if isConversation && (threadID == wanted.Conversation || slices.Contains(wanted.Helpers, threadID)) {
				found = append(found, file)
			}
		})
		if err != nil {
			return nil, err
		}
	}
	return found, nil
}

func look(ctx context.Context, folder string, take func(file string)) error {
	return filepath.WalkDir(folder, func(file string, entry fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err == nil && entry.Type().IsRegular() {
			take(file)
		}
		return err
	})
}
