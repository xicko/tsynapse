package backups

import (
	"context"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/backups/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	backupKind = "backup"
	copiesKind = "backup-copies"
	hubSubject = "hub"
)

func (s *Service) Checks() []core.Check {
	return []core.Check{
		{Kind: backupKind, Label: wording.Say("Backups are late or cannot be restored"), Look: s.lookAtBackups},
		{Kind: copiesKind, Label: wording.Say("No computer gets copies of the backups"), Look: s.lookAtCopies},
		{Kind: restoredKind, Label: wording.Say("The hub was restored from a backup"), AgainEachTime: true, Look: s.lookAtRestored, Settle: s.settleRestored},
	}
}

func (s *Service) LastBackup(context.Context) (time.Time, error) {
	kept, err := s.list()
	if err != nil || len(kept) == 0 {
		return time.Time{}, err
	}
	return kept[0].CreatedAt, nil
}

func (s *Service) lookAtBackups(ctx context.Context) ([]core.Finding, error) {
	settings, err := s.queries.GetSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the settings of the backups: %w", err)
	}
	runs, err := s.queries.GetLastRun(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the last backup: %w", err)
	}
	if !settings.Enabled {
		return []core.Finding{{Subject: hubSubject}}, nil
	}
	finding := core.Finding{Subject: hubSubject, Over: wording.Say("The hub makes backups again.")}
	if len(runs) == 0 || runs[0].Problem == nil {
		return []core.Finding{finding}, nil
	}
	failed := runs[0]
	finding.Detail = wording.Known(*failed.Problem)
	if failed.Name != nil {
		finding.Level, finding.Sure = 1, true
		finding.Title = wording.Say("A backup of the hub cannot be restored")
		finding.Action = wording.Say("Keep the older backups and look at the log of the hub. It tries the next backup, too.")
		return []core.Finding{finding}, nil
	}
	if waited := s.dependencies.Now().Sub(s.lastGood(settings)); waited >= lateAfter {
		finding.Level, finding.Sure = 1, true
		finding.Title = wording.Say("The hub has made no backup for %s", inWords(waited))
		finding.Action = wording.Say("Look at the backups in the settings. The hub tries again every few hours.")
	}
	return []core.Finding{finding}, nil
}

func (s *Service) lastGood(settings store.GetSettingsRow) time.Time {
	if kept, err := s.list(); err == nil && len(kept) > 0 && kept[0].CreatedAt.After(settings.EnabledAt) {
		return kept[0].CreatedAt
	}
	return settings.EnabledAt
}

func (s *Service) lookAtCopies(ctx context.Context) ([]core.Finding, error) {
	settings, err := s.queries.GetSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the settings of the backups: %w", err)
	}
	described, err := s.copies(ctx, settings)
	if err != nil {
		return nil, err
	}
	if !settings.Enabled || len(described.Keepers) == 0 {
		return []core.Finding{{Subject: hubSubject}}, nil
	}
	finding := core.Finding{Subject: hubSubject, Over: wording.Say("A computer has a new copy of the backups again.")}
	if described.Late {
		keeper := described.Keepers[0]
		finding.Level, finding.Sure = 1, true
		finding.Title = wording.Say("No copy of the backups for 7 days")
		finding.Detail = wording.Say("%s did not fetch the new ones.", keeper.Name)
		if keeper.Problem != "" {
			finding.Detail = wording.Known(shorten.To(keeper.Problem, longestProblem))
		}
		finding.Action = wording.Say("Turn on %s and check that it is connected.", keeper.Name)
	}
	return []core.Finding{finding}, nil
}
