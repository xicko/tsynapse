package core

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewPageStopsAtTheLimit(t *testing.T) {
	rows := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}
	self := func(id uuid.UUID) uuid.UUID { return id }

	page := NewPage(rows, 2, uuid.UUID.String, self)
	if len(page.Items) != 2 || page.NextCursor == "" {
		t.Fatalf("unexpected page %+v", page)
	}
	cursor, err := DecodeCursor(page.NextCursor)
	if err != nil || cursor != rows[1] {
		t.Fatalf("DecodeCursor() = %v, %v, want %v", cursor, err, rows[1])
	}
	if last := NewPage(rows, 3, uuid.UUID.String, self); last.NextCursor != "" {
		t.Fatalf("the last page has a cursor %q", last.NextCursor)
	}
}

func TestDecodeCursorRejectsGarbage(t *testing.T) {
	for _, cursor := range []string{"!!!", "YWJj"} {
		if _, err := DecodeCursor(cursor); err == nil {
			t.Fatalf("DecodeCursor(%q) succeeded", cursor)
		}
	}
}
