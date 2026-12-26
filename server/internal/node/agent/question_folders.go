package agent

import (
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const questionHome = "questions"

var errNoQuestionFolder = nodelink.Errorf(nodelink.CodeInternal, "the folder for this question could not be made")

type questionFolders struct {
	state  *os.Root
	home   string
	logger *slog.Logger
}

func openQuestionFolders(state *os.Root, directory string, logger *slog.Logger) (*questionFolders, error) {
	if err := state.MkdirAll(questionHome, 0o700); err != nil {
		return nil, fmt.Errorf("create the folder for questions: %w", err)
	}
	base, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return nil, fmt.Errorf("find the folder for questions: %w", err)
	}
	return &questionFolders{state: state, home: filepath.Join(base, questionHome), logger: logger}, nil
}

func (q *questionFolders) prepare(sessionID string) (string, error) {
	if !isPlainID(sessionID) {
		return "", errNoSession
	}
	if err := q.state.MkdirAll(path.Join(questionHome, sessionID), 0o700); err != nil {
		q.logger.Warn("the folder for a question was not made", "session", sessionID, "error", withoutPath(err))
		return "", errNoQuestionFolder
	}
	directory, isOwn := q.holds(filepath.Join(q.home, sessionID))
	if !isOwn {
		return "", errNoQuestionFolder
	}
	return directory, nil
}

func (q *questionFolders) holds(directory string) (resolved string, isOwn bool) {
	resolved, err := node.RealDirectory(directory)
	if err != nil {
		return "", false
	}
	return resolved, q.isOne(resolved)
}

func (q *questionFolders) isOne(directory string) bool {
	return filepath.Dir(directory) == q.home && isPlainID(filepath.Base(directory))
}

func (e *Executor) isWorkplace(roots []string, directory string) bool {
	return isAllowed(roots, directory) || e.questions.isOne(directory)
}

func (q *questionFolders) sessions() []string {
	entries, err := fs.ReadDir(q.state.FS(), questionHome)
	if err != nil {
		q.logger.Warn("list the folders for questions", "error", withoutPath(err))
	}
	var sessions []string
	for _, entry := range entries {
		if entry.IsDir() && isPlainID(entry.Name()) && len(sessions) < foldersAtMost {
			sessions = append(sessions, entry.Name())
		}
	}
	return sessions
}

func (q *questionFolders) remove(sessionID string) error {
	if !isPlainID(sessionID) {
		return errNoSession
	}
	if err := q.state.RemoveAll(path.Join(questionHome, sessionID)); err != nil {
		return fmt.Errorf("remove the folder of a question: %w", withoutPath(err))
	}
	return nil
}
