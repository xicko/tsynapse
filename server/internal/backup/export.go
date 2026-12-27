package backup

import (
	"context"
	"errors"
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
	contents, err := v.exportDatabase(archive, described, exported, withoutMissing, &summary)
	if err != nil {
		return summary, err
	}
	for _, content := range contents {
		if err := v.exportContent(ctx, exported, content, &summary); err != nil {
			return summary, err
		}
	}
	return summary, exported.finish()
}

func (v *Vault) exportDatabase(archive *archiveReader, described manifest, exported *archiveWriter, withoutMissing bool, summary *Summary) (contents []Content, err error) {
	for {
		part, content, err := archive.next()
		if errors.Is(err, io.EOF) {
			return contents, nil
		}
		if err != nil {
			return nil, err
		}
		switch {
		case part == contentsName:
			if contents, err = readContents(described, content); err == nil {
				err = v.checkPresent(contents, withoutMissing, summary)
			}
		case strings.HasPrefix(part, databasePart):
			err = exported.addStream(part, content)
		default:
			err = stray(part)
		}
		if err != nil {
			return nil, err
		}
	}
}

func (v *Vault) present(ctx context.Context, contents []Content, withoutMissing bool, summary *Summary) ([]Content, error) {
	present := make([]Content, 0, len(contents))
	for _, content := range contents {
		isPresent := v.has(content)
		if isPresent && withoutMissing {
			var err error
			if isPresent, err = matches(ctx, v.folder, contentName(content.SHA256), content); err != nil {
				return nil, err
			}
		}
		switch {
		case isPresent:
			present = append(present, content)
		case !content.IsPreview:
			summary.Lost = append(summary.Lost, content.ID)
		}
	}
	if len(summary.Lost) > 0 && !withoutMissing {
		return nil, &MissingError{Count: len(summary.Lost)}
	}
	return present, nil
}

func (v *Vault) exportContent(ctx context.Context, exported *archiveWriter, content Content, summary *Summary) error {
	if !v.has(content) {
		return nil
	}
	if !content.IsPreview {
		if err := v.exportFile(ctx, exported, content); err != nil {
			return err
		}
		summary.Files++
		return nil
	}
	preview, isWhole := readPreview(v.folder, contentName(content.SHA256), content)
	if !isWhole {
		return nil
	}
	return exported.addBytes(filesPart+content.ID.String(), preview)
}

func (v *Vault) exportFile(ctx context.Context, exported *archiveWriter, content Content) error {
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
		return &MissingError{Count: 1}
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
