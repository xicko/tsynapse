package explorer

import (
	"bufio"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	storeFolder = "explorer"
	recordEnd   = ".json"
	itemsEnd    = ".items"
	stepsEnd    = ".steps"
	newEnd      = ".new"
	storeMode   = 0o700
	recordMode  = 0o600
	longestStep = 1 << 20
)

type record struct {
	ID           string                     `json:"id"`
	Key          string                     `json:"key"`
	Kind         string                     `json:"kind"`
	State        string                     `json:"state"`
	Began        bool                       `json:"began,omitempty"`
	Names        []string                   `json:"names"`
	ItemCount    int                        `json:"itemCount"`
	DoneFiles    int64                      `json:"doneFiles"`
	DoneBytes    int64                      `json:"doneBytes"`
	Files        *int64                     `json:"files,omitempty"`
	Bytes        *int64                     `json:"bytes,omitempty"`
	Problems     []nodelink.ExplorerProblem `json:"problems,omitempty"`
	ProblemCount int                        `json:"problemCount,omitempty"`
	StartedAt    time.Time                  `json:"startedAt"`
	EndedAt      *time.Time                 `json:"endedAt,omitempty"`
	To           *nodelink.ExplorerSpot     `json:"to,omitempty"`
	Host         *nodelink.ExplorerHost     `json:"host,omitempty"`
	Name         string                     `json:"name,omitempty"`
	WhenThere    string                     `json:"whenThere,omitempty"`
	Part         string                     `json:"part,omitempty"`
	Half         *half                      `json:"half,omitempty"`
	Aside        string                     `json:"aside,omitempty"`
	Replaces     string                     `json:"replaces,omitempty"`
	Undoes       string                     `json:"undoes,omitempty"`
	IsFinal      bool                       `json:"isFinal,omitempty"`
	CanUndo      bool                       `json:"canUndo,omitempty"`
	Untold       *nodelink.ExplorerJobEnded `json:"untold,omitempty"`
}

func (j *job) told() nodelink.ExplorerJob {
	toDeviceID := ""
	if j.Host != nil {
		toDeviceID = j.Host.DeviceID
	}
	return nodelink.ExplorerJob{
		ToDeviceID: toDeviceID, IsAway: j.isAway,
		ID: j.ID, Kind: j.Kind, State: j.State, Names: j.Names, ItemCount: j.ItemCount, DoneFiles: j.DoneFiles, DoneBytes: j.DoneBytes, Files: j.Files, Bytes: j.Bytes,
		Current: j.current, Question: j.question, Problems: slices.Clone(j.Problems), ProblemCount: j.ProblemCount, CanUndo: j.CanUndo && j.isOver, CanRetry: j.canRetry(), Undoes: j.Undoes, StartedAt: j.StartedAt, EndedAt: j.EndedAt,
	}
}

func firstNames(items []chosen) []string {
	names := []string{}
	for _, item := range items[:min(len(items), mostNames)] {
		names = append(names, cmp.Or(nodelink.ShownExplorerName(item.As), path.Base(item.Path)))
	}
	return names
}

type store struct{ root *os.Root }

func openStore(folder string) (*store, error) {
	folder = filepath.Join(folder, storeFolder)
	if err := os.MkdirAll(folder, storeMode); err != nil {
		return nil, fmt.Errorf("make the folder for jobs with files: %w", err)
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, fmt.Errorf("open the folder for jobs with files: %w", err)
	}
	return &store{root: root}, nil
}

func (s *store) load() (map[string]*job, error) {
	entries, err := fs.ReadDir(s.root.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("read the jobs with files: %w", err)
	}
	known := map[string]*job{}
	for _, entry := range entries {
		id, isRecord := strings.CutSuffix(entry.Name(), recordEnd)
		if !isRecord {
			continue
		}
		var read job
		isWhole := s.read(entry.Name(), &read.record) && read.ID == id
		read.isOver = read.EndedAt != nil
		if isWhole && !read.isOver {
			read.State = jobWaiting
			isWhole = s.read(id+itemsEnd, &read.items)
		}
		if isWhole {
			known[id] = &read
		}
	}
	for _, entry := range entries {
		id, _, _ := strings.Cut(entry.Name(), ".")
		if known[id] == nil {
			_ = s.root.RemoveAll(entry.Name())
		}
	}
	return known, nil
}

func (s *store) read(name string, into any) bool {
	content, err := s.root.ReadFile(name)
	return err == nil && json.Unmarshal(content, into) == nil
}

func (s *store) keep(made *job) error {
	return errors.Join(s.write(made.ID+itemsEnd, made.items), s.save(made.record))
}

func (s *store) save(told record) error {
	return s.write(told.ID+recordEnd, told)
}

func (s *store) write(name string, told any) error {
	return writeWhole(s.root, name, told)
}

func writeWhole(folder *os.Root, name string, told any) error {
	content, err := json.Marshal(told)
	if err != nil {
		return err
	}
	file, err := folder.OpenFile(name+newEnd, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, recordMode)
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	if err := errors.Join(err, file.Sync(), file.Close()); err != nil {
		return err
	}
	return folder.Rename(name+newEnd, name)
}

func (s *store) follow(id string) (*os.File, error) {
	return s.root.OpenFile(id+stepsEnd, os.O_CREATE|os.O_APPEND|os.O_WRONLY, recordMode)
}

func (s *store) steps(id string) ([]step, error) {
	file, err := s.root.Open(id + stepsEnd)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	var steps []step
	lines := bufio.NewScanner(file)
	lines.Buffer(nil, longestStep)
	for lines.Scan() {
		var next step
		if json.Unmarshal(lines.Bytes(), &next) == nil {
			steps = append(steps, next)
		}
	}
	return steps, lines.Err()
}

func (s *store) forget(id string) {
	for _, end := range []string{recordEnd, itemsEnd, stepsEnd} {
		_ = s.root.Remove(id + end)
	}
}

func (s *store) close() {
	_ = s.root.Close()
}
