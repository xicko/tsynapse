package backup

import (
	"bytes"
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/backup/store"
)

const attachmentsTable = "agent_attachments"

func hasAttachments(tables []table) bool {
	return slices.ContainsFunc(tables, func(saved table) bool { return saved.Name == attachmentsTable })
}

func listContents(ctx context.Context, queries *store.Queries, tables []table) ([]store.ListContentsRow, error) {
	contents, err := queries.ListContents(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the files: %w", err)
	}
	if hasAttachments(tables) {
		attachments, err := queries.ListAttachments(ctx)
		if err != nil {
			return nil, fmt.Errorf("list the attachments for agents: %w", err)
		}
		for _, attachment := range attachments {
			contents = append(contents, store.ListContentsRow(attachment))
		}
	}
	if hasPreviews(tables) {
		previews, err := queries.ListPreviews(ctx)
		if err != nil {
			return nil, fmt.Errorf("list the previews of files: %w", err)
		}
		for _, preview := range previews {
			contents = append(contents, store.ListContentsRow(preview))
		}
	}
	slices.SortFunc(contents, func(left, right store.ListContentsRow) int { return bytes.Compare(left.ID[:], right.ID[:]) })
	return contents, nil
}

func listNames(ctx context.Context, queries *store.Queries, tables []table, ids []uuid.UUID) ([]string, error) {
	names, err := queries.ListNames(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("name the missing files: %w", err)
	}
	if !hasAttachments(tables) {
		return names, nil
	}
	attachments, err := queries.ListAttachmentNames(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("name the missing attachments for agents: %w", err)
	}
	return slices.Sorted(slices.Values(append(names, attachments...))), nil
}
