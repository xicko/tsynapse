package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

const daysInWeek = 7

func (v *Vault) Export(ctx context.Context, name string, output io.Writer, withoutMissing bool) (Summary, error) {
	file, err := v.Open(name)
	if err != nil {
		return Summary{}, err
	}
	defer func() { _ = file.Close() }()
	archive, described, err := openArchive(untilCancelled{ctx, file})
	if err != nil {
		return Summary{}, err
	}
	summary := Summary{CreatedAt: described.CreatedAt, Version: described.Version, Unsaved: described.Unsaved}
	whole := described
	whole.Contents = ""
	exported, err := newArchiveWriter(output, whole)
	if err != nil {
		return summary, err
	}
	var contents []Content
	for {
		part, content, err := archive.next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return summary, err
		}
		switch {
		case part == contentsName:
			if contents, err = readContents(described, content); err == nil {
				err = v.checkPresent(contents, withoutMissing, &summary)
			}
		case strings.HasPrefix(part, databasePart):
			err = exported.addStream(part, content)
		default:
			err = stray(part)
		}
		if err != nil {
			return summary, err
		}
	}
	for _, content := range contents {
		if !v.has(content) {
			continue
		}
		if content.IsPreview {
			if preview, isWhole := readPreview(v.folder, contentName(content.SHA256), content); isWhole {
				if err := exported.addBytes(filesPart+content.ID.String(), preview); err != nil {
					return summary, err
				}
			}
			continue
		}
		if err := v.exportContent(ctx, exported, content); err != nil {
			return summary, err
		}
		summary.Files++
	}
	return summary, exported.finish()
}

func (v *Vault) checkPresent(contents []Content, withoutMissing bool, summary *Summary) error {
	for _, content := range withoutPreviews(contents) {
		if !v.has(content) {
			summary.Lost = append(summary.Lost, content.ID)
		}
	}
	if len(summary.Lost) > 0 && !withoutMissing {
		return &MissingError{Count: len(summary.Lost)}
	}
	return nil
}

func (v *Vault) exportContent(ctx context.Context, exported *archiveWriter, content Content) error {
	file, err := v.OpenContent(content.SHA256)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	name := filesPart + content.ID.String()
	if err := exported.add(name, content.Size, untilCancelled{ctx, file}); err != nil {
		return err
	}
	if exported.checksums[name] != content.SHA256 {
		return fmt.Errorf("%w: the content of the file %s is not what was saved", ErrDamaged, content.ID)
	}
	return nil
}

func IsDueThisWeek(name string, now time.Time) bool {
	sum := 0
	for _, letter := range []byte(name) {
		sum += int(letter)
	}
	return sum%daysInWeek == int(now.Unix()/(24*60*60)%daysInWeek)
}
