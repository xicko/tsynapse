package files

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/files/store"
)

const (
	bySize       = "size"
	byAge        = "oldest"
	sizeBytesLen = 8
)

type EntriesInput struct {
	core.PageInput
	Search string `query:"search" maxLength:"200" doc:"Finds files by their name, and groups by their name and by the names of their files"`
	Order  string `query:"order" enum:"newest,oldest,size" default:"newest" doc:"Newest, oldest or largest first. A cursor belongs to the order that it came from"`
}

type FileEntry struct {
	File  *File      `json:"file,omitempty"`
	Group *FileGroup `json:"group,omitempty"`
}

type entry struct {
	id        uuid.UUID
	isGroup   bool
	sizeBytes int64
}

func (s *Service) listFileEntries(ctx context.Context, input *EntriesInput) (*core.Output[core.Page[FileEntry]], error) {
	if !storable(input.Search) {
		return nil, invalid("query.search", "must be plain text", nil)
	}
	list := s.newestEntries
	switch input.Order {
	case byAge:
		list = s.oldestEntries
	case bySize:
		list = s.largestEntries
	}
	entries, err := list(ctx, input)
	if err != nil {
		return nil, err
	}
	next := ""
	if len(entries) > input.Limit {
		entries = entries[:input.Limit]
		next = cursorAfter(entries[input.Limit-1], input.Order)
	}
	items, err := s.describeEntries(ctx, entries)
	if err != nil {
		return nil, err
	}
	return &core.Output[core.Page[FileEntry]]{Body: core.Page[FileEntry]{Items: items, NextCursor: next}}, nil
}

func (s *Service) newestEntries(ctx context.Context, input *EntriesInput) ([]entry, error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListNewestEntries(ctx, store.ListNewestEntriesParams{
		Now:      s.dependencies.Now(),
		Before:   before,
		Search:   input.Search,
		RowLimit: int64(input.Limit) + 1,
	})
	if err != nil {
		return nil, fmt.Errorf("list files and groups: %w", err)
	}
	entries := make([]entry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, entry{id: row.ID, isGroup: row.IsGroup})
	}
	return entries, nil
}

func (s *Service) oldestEntries(ctx context.Context, input *EntriesInput) ([]entry, error) {
	var after uuid.UUID
	if input.Cursor != "" {
		last, err := core.DecodeCursor(input.Cursor)
		if err != nil {
			return nil, err
		}
		after = last
	}
	rows, err := s.queries.ListOldestEntries(ctx, store.ListOldestEntriesParams{
		Now:      s.dependencies.Now(),
		After:    after,
		Search:   input.Search,
		RowLimit: int64(input.Limit) + 1,
	})
	if err != nil {
		return nil, fmt.Errorf("list files and groups by age: %w", err)
	}
	entries := make([]entry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, entry{id: row.ID, isGroup: row.IsGroup})
	}
	return entries, nil
}

func (s *Service) largestEntries(ctx context.Context, input *EntriesInput) ([]entry, error) {
	size, before, err := decodeSizeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListLargestEntries(ctx, store.ListLargestEntriesParams{
		Now:         s.dependencies.Now(),
		SmallerThan: size,
		Before:      before,
		Search:      input.Search,
		RowLimit:    int64(input.Limit) + 1,
	})
	if err != nil {
		return nil, fmt.Errorf("list files and groups by size: %w", err)
	}
	entries := make([]entry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, entry{id: row.ID, isGroup: row.IsGroup, sizeBytes: row.SizeBytes})
	}
	return entries, nil
}

func (s *Service) describeEntries(ctx context.Context, entries []entry) ([]FileEntry, error) {
	var fileIDs, groupIDs []uuid.UUID
	for _, entry := range entries {
		if entry.isGroup {
			groupIDs = append(groupIDs, entry.id)
		} else {
			fileIDs = append(fileIDs, entry.id)
		}
	}
	rows, err := s.queries.ListFilesByID(ctx, fileIDs)
	if err != nil {
		return nil, fmt.Errorf("read the listed files: %w", err)
	}
	files := make(map[uuid.UUID]File, len(rows))
	for _, row := range rows {
		files[row.ID] = fileFrom(row)
	}
	groups, err := s.summarize(ctx, groupIDs)
	if err != nil {
		return nil, err
	}
	items := make([]FileEntry, 0, len(entries))
	for _, entry := range entries {
		if group, found := groups[entry.id]; found {
			items = append(items, FileEntry{Group: &group})
		} else if file, found := files[entry.id]; found {
			items = append(items, FileEntry{File: &file})
		}
	}
	return items, nil
}

func cursorAfter(last entry, order string) string {
	if order != bySize {
		return core.EncodeCursor(last.id)
	}
	return base64.RawURLEncoding.EncodeToString(append(binary.BigEndian.AppendUint64(nil, uint64(max(0, last.sizeBytes))), last.id[:]...))
}

func decodeSizeCursor(cursor string) (int64, uuid.UUID, error) {
	if cursor == "" {
		return math.MaxInt64, uuid.Max, nil
	}
	invalidCursor := huma.Error400BadRequest("the cursor is not valid")
	decoded, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil || len(decoded) != sizeBytesLen+len(uuid.UUID{}) {
		return 0, uuid.Nil, invalidCursor
	}
	size := binary.BigEndian.Uint64(decoded)
	if size > math.MaxInt64 {
		return 0, uuid.Nil, invalidCursor
	}
	return int64(size), uuid.UUID(decoded[sizeBytesLen:]), nil
}
