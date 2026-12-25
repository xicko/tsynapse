package update

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/installed"
)

const (
	recordMode    = 0o600
	largestRecord = 64 << 10
)

type Program struct {
	Release string `json:"release"`
	BuiltAt int64  `json:"builtAt"`
	SHA256  string `json:"sha256"`
}

func (p Program) isSameRelease(other Program) bool {
	return p.Release == other.Release && p.BuiltAt == other.BuiltAt
}

type record struct {
	From     Program `json:"from"`
	To       Program `json:"to"`
	Attempts int     `json:"attempts"`
	Problem  string  `json:"problem,omitempty"`
}

func (r record) besides(own Program) Program {
	switch {
	case r.To.isSameRelease(own):
		return r.From
	case r.From.isSameRelease(own):
		return r.To
	default:
		return Program{}
	}
}

func (r record) triedAgain(own, target Program) record {
	next := record{From: own, To: target}
	if r.To == target {
		next.Attempts, next.Problem = r.Attempts, r.Problem
	}
	return next
}

func readRecord(path string) (record, error) {
	found, err := read[record](path)
	if err != nil {
		return record{}, fmt.Errorf("read the record of updates: %w", err)
	}
	return found, nil
}

func (r record) write(path string) error {
	if err := write(path, r); err != nil {
		return fmt.Errorf("write the record of updates: %w", err)
	}
	return nil
}

func read[Content any](path string) (Content, error) {
	var found, nothing Content
	file, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if errors.Is(err, os.ErrNotExist) {
		return nothing, nil
	}
	if err != nil {
		return nothing, err
	}
	defer func() { _ = file.Close() }()
	if err := json.NewDecoder(io.LimitReader(file, largestRecord)).Decode(&found); err != nil {
		return nothing, err
	}
	return found, nil
}

func write(path string, content any) error {
	encoded, err := json.Marshal(content)
	if err != nil {
		return err
	}
	folder, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("open the settings folder: %w", err)
	}
	defer func() { _ = folder.Close() }()
	unfinished := filepath.Base(path) + ".new"
	if err := writeSynced(folder, unfinished, encoded); err != nil {
		return errors.Join(err, installed.Remove(path+".new"))
	}
	return folder.Rename(unfinished, filepath.Base(path))
}

func writeSynced(folder *os.Root, name string, content []byte) (err error) {
	file, err := folder.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, recordMode)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	if _, err := file.Write(content); err != nil {
		return err
	}
	return file.Sync()
}
