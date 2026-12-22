package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
)

const rosterSuffix = ".processes"

type roster struct {
	folder    *os.Root
	sessionID string
	logger    *slog.Logger
}

func (r roster) save(processes map[int]int64) {
	if err := r.replace(processes); err != nil {
		r.logger.Warn("the processes of an agent are only in memory", "session", r.sessionID, "error", err)
	}
}

func (r roster) replace(processes map[int]int64) error {
	name := r.sessionID + rosterSuffix
	if len(processes) == 0 {
		if err := r.folder.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove the list of processes: %w", err)
		}
		return nil
	}
	encoded, err := json.Marshal(processes)
	if err != nil {
		return fmt.Errorf("encode the list of processes: %w", err)
	}
	if err := r.folder.WriteFile(name+".new", encoded, 0o600); err != nil {
		return fmt.Errorf("write the list of processes: %w", err)
	}
	if err := r.folder.Rename(name+".new", name); err != nil {
		return fmt.Errorf("replace the list of processes: %w", err)
	}
	return nil
}

func (r roster) load() map[int]int64 {
	encoded, err := r.folder.ReadFile(r.sessionID + rosterSuffix)
	if err != nil {
		return nil
	}
	var processes map[int]int64
	if json.Unmarshal(encoded, &processes) != nil {
		return nil
	}
	return processes
}
