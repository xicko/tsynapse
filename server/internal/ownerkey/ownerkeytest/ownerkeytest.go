package ownerkeytest

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/ownerkey"
)

const (
	Administrator = 0
	SomeUser      = 501
)

type Phone struct {
	private *ecdsa.PrivateKey
	Key     ownerkey.PublicKey
}

func NewPhone(t *testing.T) Phone {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := x509.MarshalPKIXPublicKey(&private.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ownerkey.ParsePublicKey(encoded)
	if err != nil {
		t.Fatal(err)
	}
	return Phone{private: private, Key: key}
}

func (p Phone) Sign(t *testing.T, statement ownerkey.Statement) []byte {
	t.Helper()
	digest := sha256.Sum256(statement.SignedBytes())
	signature, err := ecdsa.SignASN1(rand.Reader, p.private, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	return signature
}

func Folder(t *testing.T) string {
	t.Helper()
	folder := t.TempDir()
	root, err := os.OpenRoot(folder)
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(root.Chmod(".", 0o755), root.Close()); err != nil {
		t.Fatal(err)
	}
	return folder
}

func Place(folder string, user int) ownerkey.Place {
	return ownerkey.Place{
		File: filepath.Join(folder, "tsynapse", "owner-keys.json"), User: user,
		Look: func(path string) (ownerkey.Found, error) {
			found, err := os.Lstat(path)
			if err != nil {
				return ownerkey.Found{}, err
			}
			below, err := filepath.Rel(folder, path)
			if isOurs := err == nil && filepath.IsLocal(below); !isOurs {
				return ownerkey.Found{Mode: fs.ModeDir | 0o755}, nil
			}
			return ownerkey.Found{Mode: found.Mode()}, nil
		},
	}
}
