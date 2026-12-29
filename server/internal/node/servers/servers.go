package servers

import (
	"bufio"
	"context"
	"io"
	"io/fs"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	SFTP   = "sftp"
	SMB    = "smb"
	WebDAV = "webdav"
	FTP    = "ftp"
)

const readAhead = 1 << 20

type System int

const (
	AnySystem System = iota
	Unix
	Windows
)

var (
	ErrLogin         = nodelink.Errorf(nodelink.CodeExplorerLogin, "the server refuses this name or password")
	ErrUnreachable   = nodelink.Errorf(nodelink.CodeExplorerUnreachable, "the server does not answer")
	ErrNoFiles       = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "the server answers, but it offers no files this way")
	ErrElsewhere     = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "the server sends one on to another address. Give that one")
	ErrOnlyEncrypted = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "the server accepts only an encrypted connection")
	ErrNotEncrypted  = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "the server offers no encrypted connection")
	ErrNewKind       = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "tsynapse on this computer cannot connect to such a server")

	errUnknownKey = nodelink.Errorf(nodelink.CodeExplorerChangedKey, "this computer does not know the key of the server yet. Compare it before you trust it")
	errChangedKey = nodelink.Errorf(nodelink.CodeExplorerChangedKey, "the server shows another key than before. Somebody may stand between, or it was set up anew")
)

type Server struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Host        string `json:"host"`
	Port        int    `json:"port,omitempty"`
	Login       string `json:"login,omitempty"`
	Password    string `json:"password,omitempty"`
	Folder      string `json:"folder,omitempty"`
	IsEncrypted bool   `json:"isEncrypted,omitempty"`
	Fingerprint string `json:"fingerprint,omitempty"`
	KeyType     string `json:"keyType,omitempty"`
}

type KeyError struct {
	Fingerprint string
	IsChanged   bool
}

func (e *KeyError) Error() string {
	return e.Unwrap().Error()
}

func (e *KeyError) Unwrap() error {
	if e.IsChanged {
		return errChangedKey
	}
	return errUnknownKey
}

type File interface {
	io.Closer

	Stat() (fs.FileInfo, error)
	Part(offset, length int64) (io.ReadCloser, error)
}

type direct interface {
	io.ReaderAt
	io.Closer

	Stat() (fs.FileInfo, error)
}

type opened struct{ direct }

func (o opened) Part(offset, length int64) (io.ReadCloser, error) {
	return io.NopCloser(bufio.NewReaderSize(io.NewSectionReader(o.direct, offset, length), readAhead)), nil
}

type Session interface {
	Root() string
	KeyType() string
	System() System
	List(ctx context.Context, folder string) ([]fs.FileInfo, error)
	Look(path string) (fs.FileInfo, error)
	Follow(path string) (fs.FileInfo, error)
	Target(link string) (string, error)
	Open(path string) (File, error)
	MakeFolder(path string) error
	Rename(from, to string) error
	Remove(path string, isFolder bool) error
	Replace(from, to, aside string) error
	Write(path string, one Upload) error
	Dress(path string, mode fs.FileMode, changed time.Time) error
	Wait()
	Close() error
}

func Connect(ctx context.Context, server Server) (Session, error) {
	switch server.Kind {
	case SFTP:
		return connectSFTP(ctx, server)
	case SMB:
		return connectSMB(ctx, server)
	case WebDAV:
		return connectWebDAV(ctx, server)
	case FTP:
		return connectFTP(ctx, server)
	default:
		return nil, ErrNewKind
	}
}
