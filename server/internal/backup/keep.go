package backup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"time"

	"github.com/xicko/tsynapse/server/internal/backup/store"
)

type Request struct {
	Reason  string
	Version string
	Now     time.Time
}

type Saved struct {
	Summary
	Kept

	Added []string
}

func (v *Vault) Save(ctx context.Context, from Place, request Request) (Saved, error) {
	if !reasonShape.MatchString(request.Reason) {
		return Saved{}, errors.New("the reason for a backup is made of small letters and hyphens")
	}
	release, err := v.hold(ctx)
	if err != nil {
		return Saved{}, err
	}
	defer release()
	if err := v.removePartsExcept(""); err != nil {
		return Saved{}, err
	}
	var saved Saved
	saved.Summary, err = withSnapshot(ctx, from, request.Version, request.Now, func(taken *snapshot) error {
		files, err := openFiles(from.FilesDir, taken.described.FileStoreID, true)
		if err != nil {
			return err
		}
		defer func() { _ = files.Close() }()
		if err := v.makeRoomFor(ctx, taken, request.Now); err != nil {
			return err
		}
		taken.files = files
		kept, err := v.adoptAll(ctx, taken, &saved)
		if err != nil {
			return err
		}
		saved.Kept, err = v.write(ctx, taken, kept, request.Reason)
		return err
	})
	return saved, err
}

func (v *Vault) makeRoomFor(ctx context.Context, taken *snapshot, now time.Time) error {
	size, err := store.New(taken).MeasureDatabase(ctx)
	if err != nil {
		return fmt.Errorf("measure the database: %w", err)
	}
	expected := size / 2
	kept, err := v.List(now)
	if err != nil {
		return err
	}
	if len(kept) > 0 {
		expected = kept[0].Size + kept[0].Size/2
	}
	return v.makeRoom(ctx, expected+v.reserve, now)
}

func (v *Vault) adoptAll(ctx context.Context, taken *snapshot, saved *Saved) ([]Content, error) {
	kept := []Content{}
	for _, row := range taken.contents {
		if !row.Completed {
			continue
		}
		content := describe(row)
		if v.has(content) {
			kept = append(kept, content)
			continue
		}
		adopted, err := v.adopt(ctx, taken.files, &content)
		if err != nil && (!content.IsPreview || ctx.Err() != nil || errors.As(err, new(*NoRoomError))) {
			return nil, err
		}
		if content.IsPreview && (err != nil || !adopted) {
			continue
		}
		if !adopted {
			taken.summary.Lost = append(taken.summary.Lost, row.ID)
			continue
		}
		kept = append(kept, content)
		saved.Added = append(saved.Added, content.SHA256)
	}
	taken.summary.Files = len(withoutPreviews(kept))
	if len(saved.Added) == 0 {
		return kept, nil
	}
	return kept, syncFolder(v.folder, contentsFolder)
}

func (v *Vault) adopt(ctx context.Context, files *os.Root, content *Content) (bool, error) {
	name := content.storedName()
	present, err := files.Stat(name)
	if errors.Is(err, fs.ErrNotExist) || err == nil && !isContent(present, *content) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("measure a file: %w", err)
	}
	if content.SHA256 == "" {
		if content.SHA256, _, err = digestIn(ctx, files, name); err != nil {
			return false, err
		}
	}
	target := contentName(content.SHA256)
	if _, err := v.folder.Lstat(target + damagedSuffix); err == nil {
		if isWhole, err := matches(ctx, files, name, *content); !isWhole || err != nil {
			return false, err
		}
	}
	if err := v.folder.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("replace a saved file: %w", err)
	}
	if entry, err := files.Lstat(name); err == nil && entry.Mode().IsRegular() && files.Link(name, keptContent(content.SHA256)) == nil && v.has(*content) {
		return true, nil
	}
	return true, v.adoptCopy(ctx, files, *content)
}

func (v *Vault) adoptCopy(ctx context.Context, files *os.Root, content Content) error {
	source, err := files.Open(content.storedName())
	if err != nil {
		return fmt.Errorf("open a file: %w", err)
	}
	defer func() { _ = source.Close() }()
	return v.AddContent(content.SHA256, content.Size, untilCancelled{ctx, source})
}

func (v *Vault) AddContent(checksum string, size int64, input io.Reader) error {
	if err := v.checkRoom(size); err != nil {
		return err
	}
	target := contentName(checksum)
	if err := errors.Join(removeIfThere(v.folder, target+partSuffix), writeFile(v.folder, target+partSuffix, input)); err != nil {
		return errors.Join(err, removeIfThere(v.folder, target+partSuffix))
	}
	if err := v.folder.Rename(target+partSuffix, target); err != nil {
		return fmt.Errorf("keep a file: %w", err)
	}
	return nil
}

func (v *Vault) write(ctx context.Context, taken *snapshot, contents []Content, reason string) (Kept, error) {
	encoded, err := json.Marshal(contents)
	if err != nil {
		return Kept{}, fmt.Errorf("describe the files: %w", err)
	}
	taken.described.Contents = digestOf(encoded)
	name := nameOf(taken.described.CreatedAt, reason)
	if _, err := v.folder.Lstat(name); !errors.Is(err, fs.ErrNotExist) {
		return Kept{}, fmt.Errorf("there is already a backup with the name %s", name)
	}
	part := name + partSuffix
	size, err := v.writePart(part, func(output io.Writer) error {
		archive, err := newArchiveWriter(output, taken.described)
		if err != nil {
			return err
		}
		if err := errors.Join(archive.addContents(encoded), taken.saveTables(ctx, archive)); err != nil {
			return err
		}
		return archive.finish()
	})
	if err == nil {
		err = v.publish(ctx, part, name)
	}
	if err != nil {
		return Kept{}, errors.Join(err, removeIfThere(v.folder, part))
	}
	kept, _ := describeName(name)
	kept.Size = size
	return kept, nil
}

func (v *Vault) publish(ctx context.Context, part, name string) error {
	missing, err := v.examine(ctx, part)
	if err != nil {
		return fmt.Errorf("check the backup that was just written: %w", err)
	}
	if missing = withoutPreviews(missing); len(missing) > 0 {
		return fmt.Errorf("%d files disappeared while the backup was written", len(missing))
	}
	if err := v.folder.Rename(part, name); err != nil {
		return fmt.Errorf("keep the backup: %w", err)
	}
	return syncFolder(v.folder, ".")
}

func (v *Vault) writePart(name string, fill func(output io.Writer) error) (size int64, err error) {
	file, err := v.folder.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, entryMode)
	if err != nil {
		return 0, fmt.Errorf("create the backup: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	output := &guardedWriter{vault: v, output: file}
	if err := fill(output); err != nil {
		return 0, err
	}
	if err := file.Sync(); err != nil {
		return 0, fmt.Errorf("write the backup to disk: %w", err)
	}
	return output.written, nil
}

type guardedWriter struct {
	vault   *Vault
	output  io.Writer
	written int64
	checked int64
}

func (w *guardedWriter) Write(content []byte) (int, error) {
	if w.written == 0 || w.written-w.checked >= checkedBytes {
		if err := w.vault.checkRoom(int64(len(content))); err != nil {
			return 0, err
		}
		w.checked = w.written
	}
	count, err := w.output.Write(content)
	w.written += int64(count)
	return count, err
}

func removeIfThere(folder *os.Root, name string) error {
	if err := folder.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove %s: %w", name, err)
	}
	return nil
}
