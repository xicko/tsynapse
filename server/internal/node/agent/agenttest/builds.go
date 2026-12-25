package agenttest

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func Build(t *testing.T, path string) []byte {
	t.Helper()
	code := make([]byte, 600<<10)
	_, _ = rand.Read(code)
	return Pack(t, path, map[string][]byte{"AndroidManifest.xml": []byte("manifest"), "classes.dex": code})
}

func Pack(t *testing.T, path string, parts map[string][]byte) []byte {
	t.Helper()
	var packed bytes.Buffer
	archive := zip.NewWriter(&packed)
	for name, content := range parts {
		part, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(archive.Close(), os.MkdirAll(filepath.Dir(path), 0o700), os.WriteFile(path, packed.Bytes(), 0o600)); err != nil {
		t.Fatal(err)
	}
	return packed.Bytes()
}
