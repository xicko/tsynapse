package files

import (
	"context"
	"errors"
	"fmt"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/diskspace"
)

const (
	diskKind   = "disk"
	folderKind = "files-folder"
	hubSubject = "hub"
)

func (s *Service) Checks() []core.Check {
	return []core.Check{
		{Kind: diskKind, Label: "The disk of the hub is full", Look: s.lookAtDisk},
		{Kind: folderKind, Label: "The files of the hub are not there", Look: s.lookAtFolder},
	}
}

func (s *Service) lookAtDisk(context.Context) ([]core.Finding, error) {
	measured, err := s.measureStore()
	if err != nil {
		return nil, err
	}
	return []core.Finding{aboutDisk(s.trend.Note(measured, s.dependencies.Now()))}, nil
}

func aboutDisk(outlook diskspace.Outlook) core.Finding {
	level, keeps := outlook.Levels()
	finding := core.Finding{
		Subject: hubSubject,
		Level:   level,
		Keeps:   keeps,
		Urgent:  level == diskspace.AlmostOut,
		Title:   fmt.Sprintf("Only %s free on the hub", diskspace.InGigabytes(outlook.Free)),
		Detail:  fmt.Sprintf("Its disk has %s. When nothing is left, the database stops, and the whole hub with it.", diskspace.InGigabytes(outlook.Total)),
		Action:  "Delete files in the app, remove what else fills the disk, or give the hub a larger one.",
		Over:    fmt.Sprintf("The hub has room again, %s are free.", diskspace.InGigabytes(outlook.Free)),
	}
	if outlook.FillsUp() {
		finding.Title = "The disk of the hub will be full " + outlook.Soon()
		finding.Detail = outlook.Pace() + " When nothing is left, the database stops, and the whole hub with it."
	}
	return finding
}

func (s *Service) lookAtFolder(ctx context.Context) ([]core.Finding, error) {
	finding := core.Finding{Subject: hubSubject, Over: "The files of the hub are there again."}
	root, err := s.openStore(ctx)
	if err == nil {
		return []core.Finding{finding}, root.Close()
	}
	if _, databaseProblem := s.queries.GetFileStoreID(ctx); databaseProblem != nil {
		return nil, fmt.Errorf("read the file store id: %w", databaseProblem)
	}
	finding.Level = 1
	finding.Title = "The files of the hub are not there"
	finding.Detail = "Its folder for files cannot be opened. Until that is solved, nobody can send or open a file."
	if errors.Is(err, errAway) {
		finding.Detail = "Its folder for files belongs to another database, or it is empty. Until that is solved, nobody can send or open a file, and nothing in the folder is changed."
	}
	finding.Action = "Look whether the disk with TSYN_FILES_DIR is connected, or restore the backup that belongs to it."
	return []core.Finding{finding}, nil
}
