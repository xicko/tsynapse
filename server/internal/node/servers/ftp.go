package servers

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net/textproto"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jlaffaye/ftp"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	listIsFresh   = 3 * time.Second
	mostLists     = 64
	mostLinksOver = 40
	modeOfFolder  = fs.ModeDir | 0o755
	modeOfFile    = 0o644
)

type ftpEntry struct{ ftp.Entry }

func (e ftpEntry) Name() string       { return e.Entry.Name }
func (e ftpEntry) Size() int64        { return int64(min(e.Entry.Size, 1<<62)) }
func (e ftpEntry) ModTime() time.Time { return e.Time }
func (e ftpEntry) IsDir() bool        { return e.Type == ftp.EntryTypeFolder }
func (e ftpEntry) Sys() any           { return nil }

func (e ftpEntry) Mode() fs.FileMode {
	switch e.Type {
	case ftp.EntryTypeFolder:
		return modeOfFolder
	case ftp.EntryTypeLink:
		return fs.ModeSymlink | fs.ModePerm
	default:
		return modeOfFile
	}
}

type ftpList struct {
	at      time.Time
	entries []ftpEntry
}

type ftpSession struct {
	wires ftpWires
	root  string
	end   context.CancelFunc

	asking        sync.Mutex
	control       *ftp.ServerConn
	isListedWhole bool
	lists         map[string]ftpList

	resting sync.Mutex
	spare   *ftp.ServerConn
}

func connectFTP(ctx context.Context, server Server) (Session, error) {
	life, end := context.WithCancel(context.WithoutCancel(ctx))
	made := &ftpSession{wires: newWires(life, server), end: end, lists: map[string]ftpList{}}
	interrupted := context.AfterFunc(ctx, end)
	err := made.enter()
	if !interrupted() {
		err = ErrUnreachable
	}
	if err != nil {
		return nil, errors.Join(err, made.Close())
	}
	return made, nil
}

func (f *ftpSession) enter() error {
	control, err := f.wires.connect(true)
	if err != nil {
		return err
	}
	f.control, f.isListedWhole = control, true
	start, err := control.CurrentDir()
	if err != nil {
		return ftpProblem(err)
	}
	f.root = path.Join("/", f.wires.server.Folder)
	if !strings.HasPrefix(f.wires.server.Folder, "/") {
		f.root = path.Join("/", start, f.wires.server.Folder)
	}
	if err := control.ChangeDir(f.root); err != nil {
		return ftpProblem(err)
	}
	return f.compareLists()
}

func (f *ftpSession) compareLists() error {
	other, err := f.wires.connect(false)
	if err != nil {
		return asCut(f.control.NoOp())
	}
	if err := other.ChangeDir(f.root); err == nil {
		whole, problem := f.control.List("")
		short, otherProblem := other.List("")
		if err := errors.Join(asCut(problem), asCut(otherProblem)); err != nil {
			return errors.Join(err, other.Quit())
		}
		if slices.ContainsFunc(short, func(one *ftp.Entry) bool {
			return !slices.ContainsFunc(whole, func(same *ftp.Entry) bool { return same.Name == one.Name })
		}) {
			f.control, f.isListedWhole, other = other, false, f.control
		}
	}
	_ = other.Quit()
	return nil
}

func asCut(err error) error {
	if errors.Is(ftpProblem(err), ErrUnreachable) {
		return ErrUnreachable
	}
	return nil
}

var breaksOff = []int{ftp.StatusNotAvailable, ftp.StatusCanNotOpenDataConnection, ftp.StatusTransfertAborted}

func ftpProblem(err error) error {
	told, isTold := errors.AsType[*textproto.Error](err)
	switch {
	case err == nil:
		return nil
	case isTold && slices.Contains(breaksOff, told.Code), isBroken(err):
		return ErrUnreachable
	case isTold && told.Code == ftp.StatusFileUnavailable:
		return fs.ErrNotExist
	case isTold && (told.Code == ftp.StatusNotLoggedIn || told.Code == ftp.StatusBadFileName):
		return fs.ErrPermission
	case isTold && (told.Code == ftp.StatusExceededStorage || told.Code == ftp.Status452):
		return ErrFull
	default:
		return err
	}
}

func (f *ftpSession) ask(question func(control *ftp.ServerConn) error) error {
	for hasTried := false; ; hasTried = true {
		if f.control == nil {
			control, err := f.wires.connect(f.isListedWhole)
			if err != nil {
				return err
			}
			f.control = control
		}
		err := ftpProblem(question(f.control))
		if !errors.Is(err, ErrUnreachable) {
			return err
		}
		_ = f.control.Quit()
		f.control = nil
		if hasTried || f.wires.life.Err() != nil {
			return err
		}
	}
}

func (f *ftpSession) entriesOf(folder string, isFresh bool) ([]ftpEntry, error) {
	if known, isKnown := f.lists[folder]; isKnown && !isFresh && clock.Since(known.at) < listIsFresh {
		return known.entries, nil
	}
	delete(f.lists, folder)
	var found []ftpEntry
	err := f.ask(func(control *ftp.ServerConn) error {
		if err := control.ChangeDir(folder); err != nil {
			return err
		}
		all, err := control.List("")
		if err != nil {
			return err
		}
		found = make([]ftpEntry, 0, len(all))
		for _, one := range all {
			if one.Name != "" && one.Name != "." && one.Name != ".." && !strings.Contains(one.Name, "/") {
				found = append(found, ftpEntry{*one})
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(f.lists) >= mostLists {
		clear(f.lists)
	}
	f.lists[folder] = ftpList{at: time.Now(), entries: found}
	return found, nil
}

func (f *ftpSession) details(full string, isFresh bool) (fs.FileInfo, error) {
	f.asking.Lock()
	defer f.asking.Unlock()
	folder := ftpEntry{ftp.Entry{Name: path.Base(full), Type: ftp.EntryTypeFolder}}
	if full == "/" {
		return folder, nil
	}
	beside, err := f.entriesOf(path.Dir(full), isFresh)
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, fs.ErrPermission) {
		return nil, err
	}
	for _, one := range beside {
		if one.Name() == path.Base(full) {
			return one, nil
		}
	}
	if err == nil && !strings.HasPrefix(f.root+"/", full+"/") {
		return nil, fs.ErrNotExist
	}
	if err := f.ask(func(control *ftp.ServerConn) error { return control.ChangeDir(full) }); err != nil {
		return nil, err
	}
	return folder, nil
}

func (f *ftpSession) isBeside(full string) bool {
	beside, err := f.entriesOf(path.Dir(full), false)
	return err == nil && slices.ContainsFunc(beside, func(one ftpEntry) bool { return one.Name() == path.Base(full) })
}

func (f *ftpSession) Root() string { return f.root }

func (f *ftpSession) KeyType() string { return "" }

func (f *ftpSession) System() System { return AnySystem }

func (f *ftpSession) List(_ context.Context, folder string) ([]fs.FileInfo, error) {
	f.asking.Lock()
	defer f.asking.Unlock()
	entries, err := f.entriesOf(folder, true)
	if errors.Is(err, fs.ErrNotExist) && f.isBeside(folder) {
		return nil, fs.ErrPermission
	}
	if err != nil {
		return nil, err
	}
	found := make([]fs.FileInfo, len(entries))
	for index, one := range entries {
		found[index] = one
	}
	return found, nil
}

func (f *ftpSession) Look(full string) (fs.FileInfo, error) { return f.details(full, false) }

func (f *ftpSession) Target(link string) (string, error) {
	details, err := f.Look(link)
	if err != nil {
		return "", err
	}
	entry, isEntry := details.(ftpEntry)
	if !isEntry || entry.Target == "" {
		return "", fs.ErrInvalid
	}
	return entry.Target, nil
}

func (f *ftpSession) Follow(full string) (fs.FileInfo, error) {
	for range mostLinksOver {
		details, err := f.Look(full)
		if err != nil || details.Mode()&fs.ModeSymlink == 0 {
			return details, err
		}
		target, err := f.Target(full)
		if err != nil {
			return nil, err
		}
		if !strings.HasPrefix(target, "/") {
			target = path.Join(path.Dir(full), target)
		}
		full = path.Clean(target)
	}
	return nil, fs.ErrNotExist
}

type ftpFile struct {
	*ftpSession

	full string
}

func (f *ftpSession) Open(full string) (File, error) {
	return ftpFile{ftpSession: f, full: full}, nil
}

func (o ftpFile) Stat() (fs.FileInfo, error) { return o.details(o.full, true) }

func (ftpFile) Close() error { return nil }

func (f *ftpSession) borrow() (carrier *ftp.ServerConn, isUsed bool, err error) {
	f.resting.Lock()
	carrier, f.spare = f.spare, nil
	f.resting.Unlock()
	if carrier != nil {
		return carrier, true, nil
	}
	carrier, err = f.wires.connect(f.isListedWhole)
	return carrier, false, err
}

func (f *ftpSession) giveBack(carrier *ftp.ServerConn) {
	f.resting.Lock()
	defer f.resting.Unlock()
	if f.spare != nil || f.wires.life.Err() != nil {
		_ = carrier.Quit()
		return
	}
	f.spare = carrier
}

type ftpPart struct {
	session *ftpSession
	carrier *ftp.ServerConn
	content *ftp.Response
	left    int64
	isWhole bool
	once    sync.Once
}

func (o ftpFile) Part(offset, length int64) (io.ReadCloser, error) {
	if length <= 0 {
		return io.NopCloser(strings.NewReader("")), nil
	}
	for {
		carrier, isUsed, err := o.borrow()
		if err != nil {
			return nil, err
		}
		content, err := carrier.RetrFrom(o.full, uint64(max(offset, 0)))
		if err == nil {
			return &ftpPart{session: o.ftpSession, carrier: carrier, content: content, left: length}, nil
		}
		_ = carrier.Quit()
		err = ftpProblem(err)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fs.ErrPermission
		}
		if !isUsed || !errors.Is(err, ErrUnreachable) {
			return nil, err
		}
	}
}

func (p *ftpPart) Read(into []byte) (int, error) {
	if p.left == 0 {
		return 0, io.EOF
	}
	count, err := p.content.Read(into[:min(int64(len(into)), p.left)])
	p.left -= int64(count)
	if p.left == 0 {
		more, _ := p.content.Read(make([]byte, 1))
		p.isWhole = more == 0
		return count, nil
	}
	if errors.Is(err, io.EOF) {
		return count, io.ErrUnexpectedEOF
	}
	return count, err
}

func (p *ftpPart) Close() error {
	p.once.Do(func() {
		if p.isWhole && p.content.Close() == nil {
			p.session.giveBack(p.carrier)
			return
		}
		_ = p.carrier.Quit()
		_ = p.content.Close()
	})
	return nil
}

func (f *ftpSession) Wait() { <-f.wires.life.Done() }

func (f *ftpSession) Close() error {
	f.end()
	return nil
}
