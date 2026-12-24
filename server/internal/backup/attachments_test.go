package backup

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/google/uuid"
)

var attachmentID = uuid.MustParse("0197c0de-0000-7000-8000-000000000003")

func (p hubPlace) attach(t *testing.T) {
	t.Helper()
	p.run(t, `INSERT INTO agent_attachments (id, name, media_type, size_bytes, sha256, created_by, created_at)
		VALUES ($1, 'shot.png', 'image/png', 9, sha256('a picture'), 'nPHONE1CNTRL', now())`, attachmentID)
	p.run(t, "INSERT INTO agent_session_attachments (session_id, attachment_id, created_at) VALUES ('0197c0de-0000-7000-8000-0000000000aa', $1, now())", attachmentID)
	p.run(t, "UPDATE agent_sessions SET attachments = ARRAY[$1::uuid]", attachmentID)
	p.write(t, attachmentID.String(), "a picture")
}

func TestPicturesForAgentsAreSavedLikeFiles(t *testing.T) {
	t.Parallel()
	source, target := newPlace(t), newEmptyPlace(t)
	source.fill(t)
	source.attach(t)
	var output bytes.Buffer
	saved, err := Save(t.Context(), source.Place, &output, "test", savedAt)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Files != 3 || len(saved.Lost) != 0 {
		t.Fatalf("saved %+v", saved)
	}
	if err := restore(t.Context(), target, output.Bytes(), false); err != nil {
		t.Fatal(err)
	}
	wantSame(t, target.contents(t), source.contents(t))
	if content := target.files(t)[attachmentID.String()]; content != "a picture" {
		t.Fatalf("the picture came back as %q", content)
	}
}

func TestAPictureThatIsMissingInABackupIsNamed(t *testing.T) {
	t.Parallel()
	source, target := newKeptPlace(t), newEmptyPlace(t)
	source.fill(t)
	source.attach(t)
	small, err := os.ReadFile(filepath.Join(HubVault(source.FilesDir), source.keep(t, savedAt, "").Name))
	if err != nil {
		t.Fatal(err)
	}
	var missing *MissingError
	if err := restore(t.Context(), target, small, false); !errors.As(err, &missing) || !slices.Contains(missing.Names, "shot.png") {
		t.Fatalf("Restore() = %v, want shot.png missing", err)
	}
}
