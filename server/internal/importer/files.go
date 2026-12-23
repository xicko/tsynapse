package importer

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/importer/store"
	"github.com/xicko/tsynapse/server/internal/importer/tsync"
)

const (
	copyAttempts     = 5
	longestFileName  = 255
	longestMediaType = 255
	defaultFileName  = "file"
	defaultMediaType = "application/octet-stream"

	reasonChanged = "the content is not what was sent: its checksum is another one"
	reasonNoSpace = "there is not enough free space. tsynapse keeps 1 GiB free"
	noteLater     = "the content is on Supabase. It is loaded and checked with --apply"
	noteChecksum  = "tsync has no checksum for it, so nobody can tell whether the content is complete"
)

func (r *run) takeFile(ctx context.Context, item tsync.File) (verdict, error) {
	if item.ExpiresAt != nil && !item.ExpiresAt.After(r.Now()) {
		return skipped("it has expired"), nil
	}
	room, err := r.shelf.room()
	if err != nil {
		return verdict{}, err
	}
	expected, decision := checksumOf(item.SHA256), verdict{outcome: outcomeImported}
	if expected == nil {
		decision.notes = append(decision.notes, noteChecksum)
	}
	if r.queries == nil {
		return r.planFile(ctx, item, expected, room-r.planned, decision)
	}
	for range copyAttempts {
		problem, err := r.copyFile(ctx, item, expected, room)
		if errors.Is(err, errSweptAway) {
			continue
		}
		if problem != "" {
			return skipped(problem), nil
		}
		return decision, err
	}
	return verdict{}, errSweptAway
}

func (r *run) repeatLostFiles(ctx context.Context, section *Section, items []tsync.File) error {
	copied := []string{}
	for id, when := range r.records[kindFiles] {
		if when == recordedNow {
			copied = append(copied, id)
		}
	}
	for range copyAttempts {
		lost, err := r.queries.ForgetLostFiles(ctx, store.ForgetLostFilesParams{Kind: kindFiles, SourceIds: copied})
		if err != nil {
			return fmt.Errorf("look for lost files: %w", err)
		}
		if len(lost) == 0 {
			return nil
		}
		for _, item := range items {
			if !slices.Contains(lost, item.ID) {
				continue
			}
			decision, err := r.takeFile(ctx, item)
			if err != nil {
				return fmt.Errorf("import files %s again: %w", item.ID, err)
			}
			if decision.outcome != outcomeImported {
				section.Imported--
				section.Skipped = noted(section.Skipped, decision.reason, item.ID)
			}
		}
	}
	return errSweptAway
}

func (r *run) planFile(ctx context.Context, item tsync.File, expected []byte, room int64, decision verdict) (verdict, error) {
	size := int64(0)
	if item.StoredIn == tsync.OnSupabase && r.Contents.Supabase != nil {
		if item.Size != nil {
			size = *item.Size
		}
		if size > room {
			return skipped(reasonNoSpace), nil
		}
		decision.notes = append(decision.notes, noteLater)
	} else {
		problem, err := r.withContent(ctx, item, func(source io.Reader) error {
			received, err := readAll(ctx, io.Discard, source, room)
			size = received.size
			return errors.Join(err, compare(received, expected))
		})
		if problem != "" || err != nil {
			return skipped(problem), err
		}
	}
	r.planned += max(size, 0)
	return decision, nil
}

func (r *run) copyFile(ctx context.Context, item tsync.File, expected []byte, room int64) (problem string, err error) {
	return r.withContent(ctx, item, func(source io.Reader) error {
		draft, received, err := r.shelf.draft(ctx, source, room)
		if err != nil {
			return err
		}
		if err := compare(received, expected); err != nil {
			return errors.Join(err, r.shelf.drop(draft))
		}
		return r.publish(ctx, item, draft, received)
	})
}

var errChanged = errors.New(reasonChanged)

func compare(received content, expected []byte) error {
	if expected != nil && !bytes.Equal(received.sha256[:], expected) {
		return errChanged
	}
	return nil
}

func (r *run) withContent(ctx context.Context, item tsync.File, use func(io.Reader) error) (problem string, err error) {
	source, err := r.Contents.Open(ctx, item)
	if err == nil {
		err = use(source)
		_ = source.Close()
	}
	var stopped unreadable
	switch {
	case err == nil:
		return "", nil
	case ctx.Err() != nil:
		return "", ctx.Err()
	case errors.Is(err, errTooLarge):
		return reasonNoSpace, nil
	case errors.Is(err, errChanged):
		return reasonChanged, nil
	case errors.As(err, &stopped):
		return stopped.Error(), nil
	}
	for _, reason := range tsync.ContentProblems {
		if errors.Is(err, reason) {
			return reason.Error(), nil
		}
	}
	return "", err
}

func (r *run) publish(ctx context.Context, item tsync.File, draft string, received content) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	created := notAfter(item.CreatedAt, r.Now())
	id := idAt(created)
	err := r.queries.BeginFile(ctx, store.BeginFileParams{
		ID: id, DeviceID: r.devices.nameOf(item.DeviceID), Name: fileName(item.Name), MediaType: mediaType(item.MediaType),
		SizeBytes: received.size, Sha256: received.sha256[:],
	})
	if err != nil {
		return errors.Join(fmt.Errorf("announce a file: %w", err), r.shelf.drop(draft))
	}
	if err := r.shelf.place(draft, id); err != nil {
		return errors.Join(err, r.shelf.drop(draft), r.withdraw(ctx, id))
	}
	finished, err := r.queries.FinishFile(ctx, store.FinishFileParams{
		Kind: kindFiles, SourceID: item.ID, ID: id, CreatedAt: created, ExpiresAt: item.ExpiresAt,
	})
	if err != nil {
		return errors.Join(fmt.Errorf("finish a file: %w", err), r.withdraw(ctx, id))
	}
	if finished == 0 {
		return errors.Join(errSweptAway, r.shelf.drop(id.String()))
	}
	return nil
}

func (r *run) withdraw(ctx context.Context, id uuid.UUID) error {
	dropped, err := r.queries.DropFile(ctx, id)
	if err != nil {
		return fmt.Errorf("take back a file: %w", err)
	}
	if dropped == 0 {
		return nil
	}
	return r.shelf.drop(id.String())
}

func checksumOf(text string) []byte {
	digest, err := hex.DecodeString(strings.TrimSpace(text))
	if err != nil || len(digest) != len(content{}.sha256) {
		return nil
	}
	return digest
}

func fileName(name string) string {
	name = strings.Map(func(letter rune) rune {
		if letter == '/' || letter == '\\' || unicode.IsControl(letter) {
			return '_'
		}
		return letter
	}, clean(unmangled(name)))
	if strings.Trim(name, "._ ") == "" {
		return defaultFileName
	}
	return shortFileName(name)
}

func shortFileName(name string) string {
	characters := []rune(name)
	if len(characters) <= longestFileName {
		return name
	}
	ending := ""
	if dot := strings.LastIndex(name, "."); dot > 0 && len(name)-dot <= 16 {
		ending = name[dot:]
	}
	return cut(name, longestFileName-len([]rune(ending))) + ending
}

func mediaType(text string) string {
	text = clean(text)
	if _, _, err := mime.ParseMediaType(text); err != nil || len(text) > longestMediaType {
		return defaultMediaType
	}
	return text
}

func (r *run) prepareShelf() error {
	if r.queries == nil {
		return nil
	}
	return r.shelf.dropDrafts()
}

func daysOf(duration time.Duration) string {
	if days := int(duration.Hours() / 24); days > 0 {
		return fmt.Sprintf("%d days", days)
	}
	return duration.String()
}
