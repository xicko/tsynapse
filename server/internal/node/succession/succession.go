package succession

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const (
	fileName       = "hub.json"
	unfinishedName = fileName + ".new"
	fileMode       = 0o600
	folderMode     = 0o700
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
	settings, err := os.OpenRoot(folder)
	if err != nil {
		return nothing
	}
	content, err := settings.ReadFile(fileName)
	var known Hub
	if errors.Join(err, settings.Close()) != nil || json.Unmarshal(content, &known) != nil || known.Device != device {
		return nothing
	}
	return known
}

func Write(folder string, known Hub) error {
	content, err := json.Marshal(known)
	if err != nil {
		return fmt.Errorf("describe the hub: %w", err)
	}
	if err := os.MkdirAll(folder, folderMode); err != nil {
		return fmt.Errorf("create the settings folder: %w", err)
	}
	settings, err := os.OpenRoot(folder)
	if err != nil {
		return fmt.Errorf("open the settings folder: %w", err)
	}
	err = settings.WriteFile(unfinishedName, content, fileMode)
	if err == nil {
		err = settings.Rename(unfinishedName, fileName)
	}
	if err := errors.Join(err, settings.Close()); err != nil {
		return fmt.Errorf("store what is known about the hub: %w", err)
	}
	return nil
}

func (h Hub) IsAt(device string) bool {
	return device != "" && (device == h.Device || device == h.MovedTo)
}
