package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/backup/store"
)

func (v *Vault) examine(ctx context.Context, name string) ([]Content, error) {
	file, err := v.open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	archive, described, err := openArchive(untilCancelled{ctx, file})
	if errors.Is(err, errForeign) {
		return nil, fmt.Errorf("%w: its beginning is gone", ErrDamaged)
	}
	if err != nil {
		return nil, err
	}
	var missing []Content
	for {
		part, content, err := archive.next()
		if errors.Is(err, io.EOF) {
			return missing, nil
		}
		if err != nil {
			return nil, err
		}
		if part == contentsName {
			contents, err := readContents(described, content)
			if err != nil {
				return nil, err
			}
			missing = slices.DeleteFunc(contents, v.has)
			continue
		}
		if !strings.HasPrefix(part, databasePart) {
			return nil, stray(part)
		}
		table, err := unpacked(content)
		if err != nil {
			return nil, err
		}
		if _, err := io.Copy(io.Discard, table); err != nil {
			return nil, err
		}
	}
}

func (v *Vault) ExamineBackups(ctx context.Context, now time.Time, isDue func(name string) bool) (damaged []string, err error) {
	kept, err := v.List(now)
	if err != nil {
		return nil, err
	}
	var problems []error
	for _, candidate := range kept {
		if !isDue(candidate.Name) {
			continue
		}
		_, err := v.examine(ctx, candidate.Name)
		switch {
		case errors.Is(err, ErrDamaged):
			damaged = append(damaged, candidate.Name)
			if err := v.setAside(candidate.Name); err != nil {
				return damaged, err
			}
		case ctx.Err() != nil:
			return damaged, ctx.Err()
		case err != nil && !errors.Is(err, ErrUnknown):
			problems = append(problems, fmt.Errorf("check %s: %w", candidate.Name, err))
		}
	}
	return damaged, errors.Join(problems...)
}

func (v *Vault) ExamineContents(ctx context.Context, isDue func(checksum string) bool) (damaged []string, err error) {
	var due []Content
	err = v.eachContent(func(name string, information fs.FileInfo) error {
		if isChecksum(name) && isDue(name) {
			due = append(due, Content{SHA256: name, Size: information.Size()})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, content := range due {
		name := contentName(content.SHA256)
		isWhole, err := matches(ctx, v.folder, name, content)
		if err != nil {
			return damaged, err
		}
		if isWhole {
			continue
		}
		err = v.folder.Rename(name, name+damagedSuffix)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return damaged, fmt.Errorf("set a damaged file aside: %w", err)
		}
		damaged = append(damaged, content.SHA256)
	}
	return damaged, nil
}

func (v *Vault) Try(ctx context.Context, place Place, name string) error {
	file, err := v.Open(name)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	return try(ctx, place, file, v.checkRoom)
}

func try(ctx context.Context, place Place, file *os.File, checkRoom func(size int64) error) error {
	trial, err := openTrial(ctx, place.DatabaseURL)
	if err != nil {
		return err
	}
	defer trial.close()
	size, err := store.New(trial.maintenance).MeasureDatabaseNamed(ctx, trial.settings.Database)
	if err != nil {
		return fmt.Errorf("measure the database: %w", err)
	}
	if err := checkRoom(size + size/4); err != nil {
		return err
	}
	archive, described, err := openArchive(untilCancelled{ctx, file})
	if err != nil {
		return err
	}
	defer trial.discard()
	if err := trial.prepare(ctx, described.Migrations); err != nil {
		return err
	}
	loaded := loader{archive: archive, described: described, summary: &Summary{}}
	return trial.load(ctx, loaded.run)
}

func ForgetTrial(ctx context.Context, place Place) error {
	trial, err := openTrial(ctx, place.DatabaseURL)
	if err != nil {
		return err
	}
	trial.discard()
	trial.close()
	return nil
}
