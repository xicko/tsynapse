package archives

import (
	"archive/zip"
	"bufio"
	"compress/flate"
	"context"
	"errors"
	"io"
	"math"
	"strings"
)

const (
	isLocked     = 0x1
	madeOnUnix   = 3
	madeOnMac    = 19
	systemOffset = 8
	inflateAhead = 64 << 10
)

type place struct {
	zipped *zip.File
	offset int64
}

func (a *Archive) readZip(ctx context.Context, file File) error {
	a.list = &borrowed{from: newWindow(ctx, file, mostListBytes)}
	found, err := zip.NewReader(a.list, file.Size())
	a.list.from = nil
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return err
	}
	left, hasOpen, hasLocked := uint64(max(file.Size(), 0)), false, false
	for _, one := range found.File {
		if one.CompressedSize64 > left {
			return ErrDamaged
		}
		left -= one.CompressedSize64
		entry := zippedEntry(one)
		hasLocked = hasLocked || errors.Is(entry.problem, ErrLocked)
		hasOpen = hasOpen || !entry.IsDir() && !errors.Is(entry.problem, ErrLocked)
		if err := a.add(nameOf(one), entry); err != nil {
			return err
		}
	}
	if hasLocked && !hasOpen {
		return ErrLocked
	}
	return nil
}

func signed(size uint64) int64 {
	if size > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(size)
}

func nameOf(one *zip.File) string {
	if system := one.CreatorVersion >> systemOffset; system != madeOnUnix && system != madeOnMac {
		return strings.ReplaceAll(one.Name, `\`, "/")
	}
	return one.Name
}

func zippedEntry(one *zip.File) *Entry {
	entry := &Entry{mode: modeOf(one.Mode()), changed: timeOf(one.Modified), place: place{zipped: one}}
	if strings.HasSuffix(nameOf(one), "/") {
		entry.mode = modeOf(folderOf("/").mode)
	}
	if entry.IsDir() {
		return entry
	}
	entry.size = signed(one.UncompressedSize64)
	switch {
	case one.Flags&isLocked != 0:
		entry.problem = ErrLocked
	case one.Method != zip.Store && one.Method != zip.Deflate:
		entry.problem = ErrOtherWay
	case one.UncompressedSize64 > math.MaxInt64 || one.Method == zip.Store && one.UncompressedSize64 != one.CompressedSize64:
		entry.problem = ErrDamaged
	case Grows(entry.size, signed(one.CompressedSize64)):
		entry.problem = ErrGrows
	}
	return entry
}

func (a *Archive) openZipped(ctx context.Context, file File, one *Entry, offset, length int64) (io.ReadCloser, error) {
	begin, err := a.list.placeOf(file, one.zipped)
	if err != nil {
		return nil, err
	}
	var check *uint32
	if length == one.size && one.zipped.CRC32 != 0 {
		check = &one.zipped.CRC32
	}
	if one.zipped.Method == zip.Store {
		part, err := file.Part(begin+offset, length)
		if err != nil {
			return nil, err
		}
		return whole(part, length, check), nil
	}
	part, err := file.Part(begin, signed(one.zipped.CompressedSize64))
	if err != nil {
		return nil, err
	}
	content := flate.NewReader(bufio.NewReaderSize(part, inflateAhead))
	if err := skip(ctx, content, offset); err != nil {
		_ = part.Close()
		return nil, err
	}
	return whole(both{Reader: content, Closer: part}, length, check), nil
}

type both struct {
	io.Reader
	io.Closer
}
