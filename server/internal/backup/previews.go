package backup

import (
	"context"
	"fmt"
	"os"
	"slices"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/backup/store"
)

const (
	filesTable    = "files"
	previewColumn = "preview_id"
	previewSuffix = ".preview"
)

func hasPreviews(tables []table) bool {
	return slices.ContainsFunc(tables, func(saved table) bool {
		return saved.Name == filesTable && slices.Contains(saved.Columns, previewColumn)
	})
}

func previewName(id uuid.UUID) string {
	return id.String() + previewSuffix
}

func (c Content) storedName() string {
	if c.IsPreview {
		return previewName(c.ID)
	}
	return c.ID.String()
}

func withoutPreviews(contents []Content) []Content {
	return slices.DeleteFunc(slices.Clone(contents), func(content Content) bool { return content.IsPreview })
}

func readPreview(folder *os.Root, name string, preview Content) ([]byte, bool) {
	information, err := folder.Stat(name)
	if err != nil || !isContent(information, preview) {
		return nil, false
	}
	content, err := folder.ReadFile(name)
	return content, err == nil && digestOf(content) == preview.SHA256
}

func (l *loader) nameOf(ctx context.Context, queries *store.Queries, id uuid.UUID) (name string, isPreview bool, err error) {
	if l.previews == nil {
		l.previews = map[uuid.UUID]struct{}{}
		if hasPreviews(l.described.Tables) {
			previews, err := queries.ListPreviews(ctx)
			if err != nil {
				return "", false, fmt.Errorf("list the previews of files: %w", err)
			}
			for _, preview := range previews {
				l.previews[preview.ID] = struct{}{}
			}
		}
	}
	if _, isPreview := l.previews[id]; isPreview {
		return previewName(id), true, nil
	}
	return id.String(), false, nil
}
