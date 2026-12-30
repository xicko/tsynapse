package servers

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"sync"
	"syscall"
	"time"

	"github.com/cloudsoda/go-smb2"
	"github.com/jlaffaye/ftp"
	"github.com/pkg/sftp"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	uploadsAtOnce = 64
	whoeverMay    = 0o666
	ownerWrites   = 0o200
	statusFull    = 0xC000007F
	statusQuota   = 0xC0000044
	statusInUse   = 0xC0000043
)

var (
	ErrFull  = nodelink.Errorf(nodelink.CodeExplorerFull, "the server has no free space left")
	ErrInUse = nodelink.Errorf(nodelink.CodeExplorerBusy, "another program uses it")
)

type Upload struct {
	Content io.Reader
	Size    int64
	Mode    fs.FileMode
	Changed time.Time

	IsOnlyCopy bool

	At    int64
	Piece int64
	Kept  func(at int64)
}

func (u Upload) InPieces(write func(piece io.Reader) error) error {
	if u.Kept == nil || u.Piece <= 0 {
		return write(u.Content)
	}
	for at := u.At + u.Piece; ; at += u.Piece {
		piece := &io.LimitedReader{R: u.Content, N: u.Piece}
		if err := write(piece); err != nil {
			return err
		}
		if piece.N > 0 {
			return nil
		}
		u.Kept(at)
	}
}

func (u Upload) ways() int {
	if u.At > 0 {
		return os.O_WRONLY
	}
	return os.O_WRONLY | os.O_CREATE | os.O_EXCL
}

func CanGoOn(kind string) bool { return kind == SFTP || kind == SMB }

func (s *sftpSession) Write(full string, one Upload) error {
	file, err := s.OpenFile(full, one.ways())
	if err != nil {
		return Problem(err)
	}
	_ = file.Chmod(one.Mode | ownerWrites)
	if _, err = file.Seek(one.At, io.SeekStart); err == nil {
		err = one.InPieces(func(piece io.Reader) error {
			_, err := file.ReadFromWithConcurrency(piece, uploadsAtOnce)
			return err
		})
	}
	if err == nil && one.IsOnlyCopy {
		if err = file.Sync(); isUnknownThere(err) {
			err = nil
		}
	}
	if err := errors.Join(err, file.Close()); err != nil {
		if s.isFullFor(full, one.Size) {
			return ErrFull
		}
		return Problem(err)
	}
	return s.Dress(full, one.Mode, one.Changed)
}

func (s *sftpSession) isFullFor(full string, size int64) bool {
	disk, err := s.StatVFS(path.Dir(full))
	return err == nil && size > 0 && disk.FreeSpace() < uint64(size)
}

func (s *sftpSession) Dress(full string, mode fs.FileMode, changed time.Time) error {
	if err := Problem(errors.Join(s.Chmod(full, mode), s.Chtimes(full, changed, changed))); errors.Is(err, ErrUnreachable) {
		return err
	}
	return nil
}

func (s *sftpSession) Replace(from, to, aside string) error {
	if err := s.PosixRename(from, to); !isUnknownThere(err) {
		return Problem(err)
	}
	return replaceInSteps(s, from, to, aside)
}

func isUnknownThere(err error) bool {
	told, isTold := errors.AsType[*sftp.StatusError](err)
	return isTold && told.FxCode() == sftp.ErrSSHFxOpUnsupported
}

func Problem(err error) error {
	_, isCut := errors.AsType[*smb2.TransportError](err)
	if isCut || errors.Is(err, sftp.ErrSSHFxConnectionLost) || isBroken(err) {
		return ErrUnreachable
	}
	return err
}

type whole struct {
	io.ReadCloser

	left int64
}

func Whole(part io.ReadCloser, length int64) io.ReadCloser {
	return &whole{ReadCloser: part, left: length}
}

func (w *whole) Read(into []byte) (int, error) {
	if w.left <= 0 {
		return 0, io.EOF
	}
	count, err := w.ReadCloser.Read(into[:min(int64(len(into)), w.left)])
	w.left -= int64(count)
	if w.left == 0 {
		return count, nil
	}
	return count, Problem(err)
}

func replaceInSteps(session Session, from, to, aside string) error {
	if err := session.Rename(to, aside); err != nil {
		return err
	}
	if err := session.Rename(from, to); err != nil {
		return errors.Join(err, session.Rename(aside, to))
	}
	return session.Remove(aside, false)
}

func (s *smbSession) Write(full string, one Upload) error {
	share, inside, err := s.at(full)
	if err != nil {
		return err
	}
	if inside == "" {
		return fs.ErrPermission
	}
	file, err := share.OpenFile(inside, one.ways(), whoeverMay)
	if err != nil {
		return s.problem(err)
	}
	if _, err = file.Seek(one.At, io.SeekStart); err == nil {
		err = one.InPieces(func(piece io.Reader) error {
			_, err := file.ReadFrom(piece)
			return err
		})
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return s.problem(err)
	}
	return s.Dress(full, one.Mode, one.Changed)
}

func (s *smbSession) Dress(full string, _ fs.FileMode, changed time.Time) error {
	share, inside, err := s.at(full)
	if err != nil {
		return err
	}
	if err := s.problem(share.Chtimes(inside, changed, changed)); errors.Is(err, ErrUnreachable) {
		return err
	}
	return nil
}

func (s *smbSession) Replace(from, to, _ string) error { return s.Rename(from, to) }

type once struct {
	Upload

	mutex    sync.Mutex
	hasBegun bool
	isOver   bool
}

func (o *once) Read(into []byte) (int, error) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	if o.isOver {
		return 0, io.ErrClosedPipe
	}
	o.hasBegun = true
	return o.Content.Read(into)
}

func (o *once) Seek(offset int64, whence int) (int64, error) {
	if !o.isUntouched() || offset != 0 || whence != io.SeekStart {
		return 0, ErrUnreachable
	}
	return 0, nil
}

func (o *once) isUntouched() bool {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return !o.hasBegun
}

func (o *once) end() {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.isOver = true
}

func (w *webdavSession) Write(full string, one Upload) error {
	content := &once{Upload: one}
	defer content.end()
	return refusedAt(webdavProblem(w.client.WriteStreamWithLength(full, content, one.Size, whoeverMay)))
}

func refusedAt(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return fs.ErrPermission
	}
	return err
}

func (w *webdavSession) Dress(string, fs.FileMode, time.Time) error { return nil }

func (w *webdavSession) Replace(from, to, _ string) error {
	return webdavProblem(w.client.Rename(from, to, true))
}

func webdavRefusal(status int) error {
	switch status {
	case http.StatusInsufficientStorage:
		return ErrFull
	case http.StatusRequestEntityTooLarge:
		return syscall.EFBIG
	default:
		return nil
	}
}

func (f *ftpSession) Write(full string, one Upload) error {
	defer f.forgetLists()
	content := &once{Upload: one}
	for {
		carrier, isUsed, err := f.borrow()
		if err != nil {
			return err
		}
		if err = carrier.Stor(full, content); err == nil {
			_ = carrier.SetTime(full, one.Changed)
			f.giveBack(carrier)
			return nil
		}
		_ = carrier.Quit()
		if err = refusedAt(ftpProblem(err)); !isUsed || !content.isUntouched() || !errors.Is(err, ErrUnreachable) {
			return err
		}
	}
}

func (f *ftpSession) forgetLists() {
	f.asking.Lock()
	defer f.asking.Unlock()
	clear(f.lists)
}

func (f *ftpSession) Dress(full string, _ fs.FileMode, changed time.Time) error {
	if err := f.change(func(control *ftp.ServerConn) error { return control.SetTime(full, changed) }); errors.Is(err, ErrUnreachable) {
		return err
	}
	return nil
}

func (f *ftpSession) Replace(from, to, aside string) error {
	err := f.Rename(from, to)
	if err == nil || errors.Is(err, ErrUnreachable) {
		return err
	}
	return replaceInSteps(f, from, to, aside)
}
