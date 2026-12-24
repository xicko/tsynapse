package status

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/status/store"
)

const (
	kindFiles    = "files"
	kindBackups  = "backups"
	kindChanges  = "changes"
	kindDatabase = "database"
)

var tableKinds = []struct{ prefix, kind string }{
	{"agent_", "agents"},
	{"app_icons", "notifications"},
	{"audit_", "audit"},
	{"device", "devices"},
	{"file", kindFiles},
	{"job", "jobs"},
	{"mirror_", "notifications"},
	{"node", "devices"},
	{"notes", "notes"},
	{"notification", "notifications"},
	{"recent_notifications", "notifications"},
	{"tsync_imports", "imports"},
}

func kindOf(table string) string {
	for _, known := range tableKinds {
		if strings.HasPrefix(table, known.prefix) {
			return known.kind
		}
	}
	return kindDatabase
}

func (s *Service) storage(ctx context.Context, databaseSize int64, tables []store.ListTablesRow) ([]HubStorage, error) {
	sizes := map[string]int64{kindDatabase: databaseSize}
	for _, table := range tables {
		sizes[kindDatabase] -= table.SizeBytes
		sizes[kindOf(table.Name)] += table.SizeBytes
	}
	contents, err := s.queries.MeasureContents(ctx)
	if err != nil {
		return nil, fmt.Errorf("measure the files: %w", err)
	}
	sizes[kindFiles] += contents
	if sizes[kindChanges], err = s.queries.MeasureChangeLog(ctx); err != nil {
		s.dependencies.Logger.WarnContext(ctx, "measure the log of the database", "error", err)
	}
	if sizes[kindBackups], err = s.sources.Backups.StoredBytes(ctx); err != nil {
		s.dependencies.Logger.WarnContext(ctx, "measure the backups", "error", err)
	}
	listed := make([]HubStorage, 0, len(sizes))
	for kind, size := range sizes {
		if size > 0 {
			listed = append(listed, HubStorage{Kind: kind, SizeBytes: size})
		}
	}
	slices.SortFunc(listed, func(one, other HubStorage) int {
		return cmp.Or(cmp.Compare(other.SizeBytes, one.SizeBytes), cmp.Compare(one.Kind, other.Kind))
	})
	return listed, nil
}
