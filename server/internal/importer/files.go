package importer

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/importer/store"
	"github.com/xicko/tsynapse/server/internal/importer/tsync"
)

const (
	longestFileName  = 255
	longestMediaType = 255
	defaultFileName  = "file"
	defaultMediaType = "application/octet-stream"

	reasonChanged = "the content is not what was sent: its checksum is another one"
	reasonSize    = "the content does not have the size that tsync noted, and tsync has no checksum for it"
	reasonNoSpace = "there is not enough free space. tsynapse keeps 1 GiB free"
	noteLater     = "the content is on Supabase. It is loaded and checked with --apply"
	noteSize      = "tsync has no checksum for it, so only its size is compared"
	noteUnknown   = "tsync has neither a checksum nor a size for it, so nobody can tell whether the content is complete"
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
	switch {
	case expected == nil && item.Size == nil:
		decision.notes = append(decision.notes, noteUnknown)
	case expected == nil:
		decision.notes = append(decision.notes, noteSize)
	}
	if r.queries == nil {
		return r.planFile(ctx, item, expected, room-r.planned, decision)
	}
	problem, err := r.copyFile(ctx, item, expected, room)
	if problem != "" || err != nil {
		return skipped(problem), err
	}
	return decision, nil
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
			if err != nil {
				return err
			}
			size = received.size
			return compare(received, item, expected)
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
		if err := compare(received, item, expected); err != nil {
			return errors.Join(err, r.shelf.drop(draft))
		}
		return r.publish(ctx, item, draft, received)
	})
}

var (
	errChanged   = errors.New(reasonChanged)
	errOtherSize = errors.New(reasonSize)
)

func compare(received content, item tsync.File, expected []byte) error {
	if expected == nil {
		if item.Size != nil && *item.Size != received.size {
			return errOtherSize
		}
		return nil
	}
	if !bytes.Equal(received.sha256[:], expected) {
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
	case errors.Is(err, errOtherSize):
		return reasonSize, nil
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
	id := core.IDAt(created)
	if err := r.shelf.link(draft, id); err != nil {
		return errors.Join(err, r.shelf.drop(id.String()), r.shelf.drop(draft))
	}
	err := r.queries.ImportFile(ctx, store.ImportFileParams{
		Kind: kindFiles, SourceID: item.ID,
		ID: id, DeviceID: r.devices.nameOf(item.DeviceID), Name: fileName(item.Name), MediaType: mediaType(item.MediaType),
		SizeBytes: received.size, Sha256: received.sha256[:], ExpiresAt: item.ExpiresAt, CreatedAt: created,
	})
	if err != nil {
		return errors.Join(fmt.Errorf("store a file: %w", err), r.settleRefused(ctx, err))
	}
	return r.shelf.place(draft, id)
}

func (r *run) settleRefused(ctx context.Context, cause error) error {
	var answer *pgconn.PgError
	if !errors.As(cause, &answer) {
		return nil
	}
	return r.settleShelf(ctx)
}

func (r *run) settleShelf(ctx context.Context) error {
	links, err := r.shelf.links()
	if err != nil {
		return err
	}
	stored, err := r.queries.FindFiles(ctx, slices.Collect(maps.Keys(links)))
	if err != nil {
		return fmt.Errorf("look for the files of an earlier run: %w", err)
	}
	for id, draft := range links {
		if slices.Contains(stored, id) {
			err = r.shelf.place(draft, id)
		} else {
			err = r.shelf.drop(id.String())
		}
		if err != nil {
			return err
		}
	}
	return r.shelf.dropDrafts()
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

func daysOf(duration time.Duration) string {
	if days := int(duration.Hours() / 24); days > 0 {
		return fmt.Sprintf("%d days", days)
	}
	return duration.String()
}
