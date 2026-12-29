package explorer

import (
	"archive/zip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	zipEnd       = ".zip"
	isLocked     = 0x1
	madeOnUnix   = 3
	madeOnMac    = 19
	systemOffset = 8
	alwaysMyFile = 0o600
	firstZipYear = 1980
)

type opened struct {
	*zip.Reader

	file io.Closer
	stop stop
}

type unpacking struct {
	*worker

	stop   stop
	folder onDisk
	at     string
	last   onDisk
	times  map[string]time.Time
	failed bool
}

func (w *worker) unpack() {
	into, err := w.openDiskTarget()
	if err != nil {
		w.fail(w.job.To.Path, err)
		return
	}
	defer func() { _ = into.Close() }()
	if err := w.recall(into); err != nil {
		w.fail("", err)
		return
	}
	if err := w.weigh(into); err != nil {
		w.fail(w.job.To.Path, err)
		return
	}
	for _, item := range w.items {
		if w.mustStop() || w.isFull {
			return
		}
		if archive, isThere := w.openArchive(item); isThere {
			w.unpackInto(into, archive)
			archive.close()
		}
	}
}

func (w *worker) weigh(into onDisk) error {
	var files, bytes int64
	w.isSilent = true
	for _, item := range w.items {
		archive, isThere := w.openArchive(item)
		if !isThere {
			continue
		}
		for _, entry := range archive.File {
			if !entry.Mode().IsDir() {
				files++
				bytes += entry.FileInfo().Size()
			}
		}
		archive.close()
	}
	w.isSilent = false
	w.change(func(told *job) { told.Files, told.Bytes, told.Problems, told.ProblemCount = &files, &bytes, nil, 0 })
	space, err := diskspace.Measure(into.Path)
	if err == nil && bytes-w.job.DoneBytes > space.Free {
		return errFull
	}
	return nil
}

func (o opened) close() {
	_ = o.file.Close()
	_ = o.stop.folder.Close()
}

func (w *worker) openArchive(item chosen) (opened, bool) {
	at, isThere := w.open(item, false)
	if !isThere {
		return opened{}, false
	}
	archive, err := readArchive(at)
	if err != nil {
		w.fail(item.Path, err)
		_ = at.folder.Close()
		return opened{}, false
	}
	return archive, true
}

func readArchive(at stop) (opened, error) {
	details, err := at.folder.Lstat(at.name)
	if err != nil {
		return opened{}, err
	}
	if !details.Mode().IsRegular() {
		return opened{}, errNoFile
	}
	content, err := at.folder.Read(at.name, details)
	if err != nil {
		return opened{}, err
	}
	file, isFile := content.(*os.File)
	if !isFile {
		return opened{}, errors.Join(errNoSuchWork, content.Close())
	}
	archive, err := zip.NewReader(file, details.Size())
	switch {
	case err != nil && !errors.Is(err, zip.ErrInsecurePath):
		err = errNoZip
	case len(archive.File) > mostInFolder:
		err = errLargeZip
	default:
		return opened{Reader: archive, file: file, stop: at}, nil
	}
	return opened{}, errors.Join(err, file.Close())
}

func (w *worker) unpackInto(into onDisk, archive opened) {
	as, err := w.folderFor(into, archive.stop)
	if err != nil {
		w.fail(archive.stop.path, err)
		return
	}
	details, err := into.Lstat(as)
	if err != nil {
		w.fail(archive.stop.path, err)
		return
	}
	folder, err := into.enter(as, details)
	if err != nil {
		w.fail(archive.stop.path, err)
		return
	}
	unpacks := unpacking{worker: w, stop: archive.stop, folder: folder, times: map[string]time.Time{}}
	unpacks.all(archive.File)
	unpacks.leaveFolder()
	for name, changed := range unpacks.times {
		_ = folder.Root.Chtimes(filepath.FromSlash(name), changed, changed)
	}
	_ = folder.Close()
	if unpacks.failed {
		_ = into.Root.Remove(as)
	}
}

func (w *worker) folderFor(into onDisk, at stop) (as string, err error) {
	if known, isKnown := w.done[at.key()]; isKnown {
		return filepath.Base(known.To), nil
	}
	name := at.name
	if end := len(name) - len(zipEnd); end > 0 && strings.EqualFold(name[end:], zipEnd) {
		name = name[:end]
	}
	if isNameOfOurs(name) {
		return "", errOurName
	}
	around, err := into.Root.Stat(".")
	if err != nil {
		return "", err
	}
	as = name
	for range mostClaims {
		if err = into.Root.Mkdir(as, newFolderMode); !errors.Is(err, fs.ErrExist) {
			break
		}
		if as, err = w.freeName(load{stop: stop{name: name}, details: around, into: into}); err != nil {
			return "", err
		}
	}
	if err != nil {
		return "", asNewName(err)
	}
	w.remember(step{Kind: stepMade, Key: at.key(), Path: at.path, To: into.At(as), IsFolder: true})
	return as, nil
}

func (u *unpacking) all(entries []*zip.File) {
	for index, entry := range entries {
		if u.mustStop() || u.isFull {
			return
		}
		key := u.stop.key() + "\n" + strconv.Itoa(index)
		if _, isKnown := u.done[key]; isKnown {
			continue
		}
		name, err := nameInside(entry)
		if err == nil {
			err = u.bringOut(entry, name, key)
		}
		if err != nil {
			u.failed = true
			u.fail(path.Join(u.stop.path, nodelink.ShownExplorerName(name)), err)
		}
	}
}

func nameInside(entry *zip.File) (string, error) {
	name := entry.Name
	if system := entry.CreatorVersion >> systemOffset; system != madeOnUnix && system != madeOnMac {
		name = strings.ReplaceAll(name, `\`, "/")
	}
	name = strings.TrimSuffix(strings.TrimPrefix(name, "./"), "/")
	switch {
	case !filename.IsFolder(name) || strings.Contains(name, "\x00"):
		return name, errLeadsOut
	case !isPossibleHere(name):
		return name, errBadName
	case strings.Count(name, "/") >= deepest:
		return name, errTooDeep
	}
	for part := range strings.SplitSeq(name, "/") {
		if isNameOfOurs(part) {
			return name, errOurName
		}
	}
	return name, nil
}

func (u *unpacking) bringOut(entry *zip.File, name, key string) error {
	mode := entry.Mode()
	switch {
	case mode.IsDir():
		if err := u.goTo(name); err != nil {
			return err
		}
		u.times[name] = timeInside(entry)
		return nil
	case mode.Type() == fs.ModeSymlink:
		return errLinkInside
	case !mode.IsRegular():
		return errNoFile
	case entry.Flags&isLocked != 0:
		return errLocks
	}
	folder, as := path.Split(name)
	if err := u.goTo(strings.TrimSuffix(folder, "/")); err != nil {
		return err
	}
	return u.write(entry, name, as, key)
}

func (u *unpacking) leaveFolder() {
	if u.at != "" {
		_ = u.last.Close()
	}
	u.at, u.last = "", u.folder
}

func (u *unpacking) goTo(folder string) error {
	if u.at == folder && u.last.Root != nil {
		return nil
	}
	u.leaveFolder()
	if folder == "" {
		return nil
	}
	now, below := u.folder, ""
	for part := range strings.SplitSeq(folder, "/") {
		below = path.Join(below, part)
		next, err := u.into(now, part, below)
		if now.Root != u.folder.Root {
			err = errors.Join(err, now.Close())
		}
		if err != nil {
			return err
		}
		now = next
	}
	u.at, u.last = folder, now
	return nil
}

func (u *unpacking) into(now onDisk, part, below string) (onDisk, error) {
	err := now.Root.Mkdir(part, newFolderMode)
	if err != nil && !errors.Is(err, fs.ErrExist) {
		return onDisk{}, asNewName(err)
	}
	if err == nil {
		u.remember(step{Kind: stepMade, Path: path.Join(u.stop.path, nodelink.ShownExplorerName(below)), To: now.At(part), IsFolder: true})
	}
	details, err := now.Lstat(part)
	if err == nil && !details.IsDir() {
		err = errOtherKind
	}
	if err != nil {
		return onDisk{}, err
	}
	return now.enter(part, details)
}

type damaged struct{ io.Reader }

func (d damaged) Read(into []byte) (int, error) {
	count, err := d.Reader.Read(into)
	if err == nil || errors.Is(err, io.EOF) {
		return count, err
	}
	if _, isDisk := errors.AsType[*fs.PathError](err); isDisk {
		return count, err
	}
	return count, errDamagedZip
}

func (u *unpacking) write(entry *zip.File, name, as, key string) (err error) {
	content, err := entry.Open()
	if errors.Is(err, zip.ErrAlgorithm) {
		return errOtherZip
	}
	if err != nil {
		return errDamagedZip
	}
	defer func() { _ = content.Close() }()
	part := u.partName()
	if err := u.announcePart(u.last.At(part)); err != nil {
		return err
	}
	file, err := u.last.Root.OpenFile(part, os.O_CREATE|os.O_EXCL|os.O_WRONLY, partMode)
	if err != nil {
		return err
	}
	written, err := u.pour(damaged{content}, file)
	if err = errors.Join(err, file.Close()); err == nil {
		u.last.Dress(part, entry.Mode().Perm()&^noForeignWrite|alwaysMyFile, timeInside(entry))
		err = asNewName(u.last.Settle(part, as, false))
	}
	if err != nil {
		u.moved(-written)
		return errors.Join(err, removed(u.last, part))
	}
	made := step{Kind: stepCopied, Key: key, Path: path.Join(u.stop.path, nodelink.ShownExplorerName(name)), To: u.last.At(as), Files: 1, Bytes: written}
	if there, err := u.last.Lstat(as); err == nil {
		made.ChangedAt = there.ModTime()
	}
	u.remember(made)
	u.did(as, 1, 0)
	return nil
}

func timeInside(entry *zip.File) time.Time {
	if entry.Modified.Year() < firstZipYear {
		return time.Now()
	}
	return entry.Modified
}
