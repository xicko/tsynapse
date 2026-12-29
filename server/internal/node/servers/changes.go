package servers

import (
	"errors"
	"io/fs"
	"net/http"
	"strings"

	"github.com/jlaffaye/ftp"
	"github.com/studio-b12/gowebdav"
)

const (
	newFolderMode = 0o777
	moveToName    = "MOVE"
)

func (s *sftpSession) MakeFolder(full string) error { return asProblem(s.Mkdir(full)) }

func (s *sftpSession) Rename(from, to string) error { return asProblem(s.Client.Rename(from, to)) }

func (s *sftpSession) Remove(full string, isFolder bool) error {
	if isFolder {
		return asProblem(s.RemoveDirectory(full))
	}
	return asProblem(s.Client.Remove(full))
}

func (s *smbSession) MakeFolder(full string) error {
	share, inside, err := s.at(full)
	if err != nil {
		return err
	}
	if inside == "" {
		return fs.ErrPermission
	}
	return s.problem(share.Mkdir(inside, newFolderMode))
}

func (s *smbSession) Rename(from, to string) error {
	share, inside, err := s.at(from)
	if err != nil {
		return err
	}
	other, target, err := s.at(to)
	if err != nil {
		return err
	}
	if share != other || inside == "" || target == "" {
		return fs.ErrPermission
	}
	return s.problem(share.Rename(inside, target))
}

func (s *smbSession) Remove(full string, _ bool) error {
	share, inside, err := s.at(full)
	if err != nil {
		return err
	}
	if inside == "" {
		return fs.ErrPermission
	}
	return s.problem(share.Remove(inside))
}

func (w *webdavSession) MakeFolder(full string) error {
	return webdavProblem(w.client.Mkdir(full, newFolderMode))
}

func (w *webdavSession) Rename(from, to string) error {
	details, err := w.Look(from)
	if err != nil {
		return err
	}
	if details.IsDir() {
		from, to = gowebdav.FixSlash(from), gowebdav.FixSlash(to)
	}
	return webdavProblem(w.client.Rename(from, to, false))
}

func (w *webdavSession) Remove(full string, isFolder bool) error {
	if isFolder {
		inside, err := w.List(w.life, full)
		if err != nil {
			return err
		}
		if len(inside) > 0 {
			return fs.ErrExist
		}
		full = gowebdav.FixSlash(full)
	}
	err := w.client.Remove(full)
	if told, isTold := errors.AsType[gowebdav.StatusError](err); !isTold || told.Status != http.StatusBadRequest {
		return webdavProblem(err)
	}
	if _, err = w.Look(full); err == nil {
		return fs.ErrPermission
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func asOneAnswer(answer *http.Response) {
	switch answer.StatusCode {
	case http.StatusMultiStatus:
		answer.StatusCode = http.StatusFailedDependency
	case http.StatusConflict:
		answer.StatusCode = http.StatusNotFound
	}
}

func (f *ftpSession) change(do func(control *ftp.ServerConn) error) error {
	f.asking.Lock()
	defer f.asking.Unlock()
	if err := f.ask(func(control *ftp.ServerConn) error { return control.NoOp() }); err != nil {
		return err
	}
	clear(f.lists)
	err := ftpProblem(do(f.control))
	if errors.Is(err, fs.ErrNotExist) {
		return fs.ErrPermission
	}
	return err
}

func (f *ftpSession) MakeFolder(full string) error {
	return f.change(func(control *ftp.ServerConn) error { return control.MakeDir(full) })
}

func (f *ftpSession) Rename(from, to string) error {
	return f.change(func(control *ftp.ServerConn) error { return control.Rename(from, to) })
}

func IsSpeakable(name string) bool {
	return !strings.ContainsFunc(name, func(one rune) bool { return one < ' ' || one == 0x7f })
}

func (f *ftpSession) Remove(full string, isFolder bool) error {
	return f.change(func(control *ftp.ServerConn) error {
		if isFolder {
			return control.RemoveDir(full)
		}
		return control.Delete(full)
	})
}
