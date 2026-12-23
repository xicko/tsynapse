package backups

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/backup"
	"github.com/xicko/tsynapse/server/internal/backuplink"
	"github.com/xicko/tsynapse/server/internal/backups/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	copiesLate    = 7 * 24 * time.Hour
	tellTimeout   = 5 * time.Second
	mostSuspects  = 1000
	copiesPushKey = "backup-copies"
)

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		backuplink.MethodNewest: func(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
			return s.newest(ctx)
		},
		backuplink.MethodCopied: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return struct{}{}, s.reportCopy(ctx, nodeID, body)
		},
	}
}

func (s *Service) newest(ctx context.Context) (backuplink.Newest, error) {
	hubID, err := s.queries.GetHubID(ctx)
	if err != nil {
		return backuplink.Newest{}, fmt.Errorf("read the id of the hub: %w", err)
	}
	kept, err := s.list()
	if err != nil || len(kept) == 0 {
		return backuplink.Newest{HubID: hubID.String()}, err
	}
	return backuplink.Newest{HubID: hubID.String(), Name: kept[0].Name, Size: kept[0].Size, CreatedAt: kept[0].CreatedAt}, nil
}

func (s *Service) reportCopy(ctx context.Context, nodeID string, body json.RawMessage) error {
	var copied backuplink.Copied
	if err := json.Unmarshal(body, &copied); err != nil || !backup.IsName(copied.Name) || len(copied.Unusable) > mostSuspects {
		return nodelink.Errorf(nodelink.CodeInvalid, "the report is not valid")
	}
	if copied.Problem != "" {
		s.suspect(copied.Unusable)
		problem := brief(withoutControls(copied.Problem))
		if err := s.queries.StoreCopyProblem(ctx, store.StoreCopyProblemParams{NodeID: nodeID, Problem: problem, Now: s.dependencies.Now()}); err != nil {
			return fmt.Errorf("store why a copy failed: %w", err)
		}
		s.dependencies.Logger.Warn("a computer could not copy a backup", "node", nodeID, "name", copied.Name, "reason", problem)
		s.publish()
		return nil
	}
	if err := s.queries.StoreCopy(ctx, store.StoreCopyParams{NodeID: nodeID, Name: copied.Name, Now: s.dependencies.Now()}); err != nil {
		return fmt.Errorf("store that a copy was made: %w", err)
	}
	s.dependencies.Logger.Info("a computer has a copy of a backup", "node", nodeID, "name", copied.Name)
	s.publish()
	return nil
}

func (s *Service) suspect(names []string) {
	if len(names) == 0 {
		return
	}
	s.mutex.Lock()
	s.suspects = append(s.suspects, names...)[:min(len(s.suspects)+len(names), mostSuspects)]
	s.mutex.Unlock()
	s.wake()
}

func (s *Service) examineSuspects(ctx context.Context) (foundDamage bool, err error) {
	s.mutex.Lock()
	suspects := s.suspects
	s.suspects = nil
	s.mutex.Unlock()
	if len(suspects) == 0 {
		return false, nil
	}
	isSuspect := func(name string) bool { return slices.Contains(suspects, name) }
	err = s.withVault(func(vault *backup.Vault) error {
		contents, contentsErr := vault.ExamineContents(ctx, isSuspect)
		backups, backupsErr := vault.ExamineBackups(ctx, s.dependencies.Now(), isSuspect)
		foundDamage = len(contents)+len(backups) > 0
		return errors.Join(contentsErr, backupsErr)
	})
	return foundDamage, err
}

func (s *Service) tellKeepers(ctx context.Context) {
	for _, nodeID := range s.dependencies.Nodes.WithCapability(backuplink.Capability) {
		limited, cancel := context.WithTimeout(ctx, tellTimeout)
		if err := s.dependencies.Nodes.Call(limited, nodeID, backuplink.MethodLook, struct{}{}, nil); err != nil {
			s.dependencies.Logger.Info("a computer looks for the new backup later", "node", nodeID, "reason", err)
		}
		cancel()
	}
}

func (s *Service) copies(ctx context.Context, settings store.GetSettingsRow) (BackupCopies, error) {
	described := BackupCopies{Asked: settings.CopiesAsked, Keepers: []BackupKeeper{}}
	trusted, err := s.trust.TrustedWith(ctx, backuplink.Capability)
	if err != nil {
		return described, fmt.Errorf("list who may keep copies: %w", err)
	}
	rows, err := s.queries.ListCopies(ctx)
	if err != nil {
		return described, fmt.Errorf("list the copies: %w", err)
	}
	for _, node := range trusted {
		keeper := BackupKeeper{NodeID: node.ID, Name: node.Name, Connected: node.Connected, FromSetting: node.FromSetting}
		if index := slices.IndexFunc(rows, func(row store.BackupCopy) bool { return row.NodeID == node.ID }); index >= 0 {
			row := rows[index]
			keeper.CopiedAt = row.CopiedAt
			keeper.Backup, keeper.Problem = valueOf(row.Name), valueOf(row.Problem)
		}
		described.Keepers = append(described.Keepers, keeper)
	}
	slices.SortStableFunc(described.Keepers, func(a, b BackupKeeper) int { return b.lastCopy().Compare(a.lastCopy()) })
	described.Late = settings.Enabled && s.isLate(settings, described.Keepers)
	return described, nil
}

func withoutControls(text string) string {
	return strings.Map(func(letter rune) rune {
		if unicode.IsControl(letter) {
			return ' '
		}
		return letter
	}, text)
}

func valueOf(text *string) string {
	return *cmp.Or(text, new(string))
}

func (k BackupKeeper) lastCopy() time.Time {
	if k.CopiedAt == nil {
		return time.Time{}
	}
	return *k.CopiedAt
}

func (s *Service) isLate(settings store.GetSettingsRow, keepers []BackupKeeper) bool {
	if len(keepers) == 0 || settings.CopiesSince == nil {
		return false
	}
	last := *settings.CopiesSince
	if copied := keepers[0].lastCopy(); copied.After(last) {
		last = copied
	}
	return s.dependencies.Now().Sub(last) > copiesLate
}

func (s *Service) watchCopies(ctx context.Context) error {
	settings, err := s.queries.GetSettings(ctx)
	if err != nil {
		return fmt.Errorf("read the settings of the backups: %w", err)
	}
	described, err := s.copies(ctx, settings)
	if err != nil {
		return err
	}
	isKept := len(described.Keepers) > 0
	switch {
	case isKept != (settings.CopiesSince != nil):
		var since *time.Time
		if now := s.dependencies.Now(); isKept {
			since = &now
		}
		return s.queries.SetCopiesSince(ctx, since)
	case described.Late == settings.CopiesWarned:
		return nil
	case described.Late:
		if err := s.dependencies.Push.Send(ctx, lateMessage(described.Keepers[0])); err != nil {
			return fmt.Errorf("tell the owner about the copies: %w", err)
		}
	}
	return s.queries.SetCopiesWarned(ctx, described.Late)
}

func lateMessage(keeper BackupKeeper) core.Message {
	reason := keeper.Problem
	if reason == "" {
		reason = "Turn on " + keeper.Name + " and check that it is connected."
	}
	return core.Message{
		Title:    "No copy of the backups for 7 days",
		Body:     brief(reason),
		Category: pushCategory,
		Key:      copiesPushKey,
	}
}
