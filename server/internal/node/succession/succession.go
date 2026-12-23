package succession

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	fileName   = "hub.json"
	fileMode   = 0o600
	folderMode = 0o700
)

type Hub struct {
	Device    string `json:"device"`
	PublicKey []byte `json:"publicKey"`
	MovedTo   string `json:"movedTo,omitempty"`
}

func Read(folder, device string) Hub {
	nothing := Hub{Device: device}
	if folder == "" || device == "" {
		return nothing
	}
	content, err := os.ReadFile(filepath.Join(folder, fileName))
	var known Hub
	if err != nil || json.Unmarshal(content, &known) != nil || known.Device != device {
		return nothing
	}
	return known
}

func Write(folder string, known Hub) error {
	content, err := json.Marshal(known)
	if err != nil {
		return err
	}
	path := filepath.Join(folder, fileName)
	if present, err := os.ReadFile(path); err == nil && bytes.Equal(present, content) {
		return nil
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("read what is known about the hub: %w", err)
	}
	if err := os.MkdirAll(folder, folderMode); err != nil {
		return fmt.Errorf("create the settings folder: %w", err)
	}
	unfinished := path + ".new"
	if err := errors.Join(os.WriteFile(unfinished, content, fileMode), os.Rename(unfinished, path)); err != nil {
		return fmt.Errorf("store what is known about the hub: %w", err)
	}
	return nil
}

func (h Hub) IsAt(device string) bool {
	return device != "" && (device == h.Device || device == h.MovedTo)
}
