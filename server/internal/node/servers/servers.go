package servers

import (
	"context"
	"io"
	"io/fs"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const SFTP = "sftp"

var (
	ErrLogin       = nodelink.Errorf(nodelink.CodeExplorerLogin, "the server refuses this name or password")
	ErrUnreachable = nodelink.Errorf(nodelink.CodeExplorerUnreachable, "the server does not answer")
	ErrNoFiles     = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "the server answers, but it offers no files over SFTP")
	ErrNewKind     = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "tsynapse on this computer cannot connect to such a server")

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
	io.ReaderAt
	io.Closer

	Stat() (fs.FileInfo, error)
}

type Session interface {
	Root() string
	KeyType() string
	IsWindows() bool
	List(ctx context.Context, folder string) ([]fs.FileInfo, error)
	Look(path string) (fs.FileInfo, error)
	Follow(path string) (fs.FileInfo, error)
	Target(link string) (string, error)
	Open(path string) (File, error)
	Space() (diskspace.Space, error)
	Wait()
	Close() error
}

func Connect(ctx context.Context, server Server) (Session, error) {
	if server.Kind != SFTP {
		return nil, ErrNewKind
	}
	return connectSFTP(ctx, server)
}
