package folders

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"slices"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	stateName   = "state.json"
	mostFolders = 50
	mostPeers   = 50
	longestName = 200
)

type state struct {
	Wanted    []nodelink.WantedFolder `json:"wanted"`
	Rests     bool                    `json:"rests,omitempty"`
	Lost      bool                    `json:"lost,omitempty"`
	Kept      map[string]kept         `json:"kept"`
	ListensAt netip.AddrPort          `json:"listensAt"`
}

type kept struct {
	Path    string `json:"path"`
	Joining string `json:"joining"`
}

func readState(root *os.Root) (state, error) {
	content, err := root.ReadFile(stateName)
	if errors.Is(err, fs.ErrNotExist) {
		return state{Kept: map[string]kept{}}, nil
	}
	if err != nil {
		return state{}, fmt.Errorf("read which folders this computer keeps: %w", err)
	}
	var known state
	if json.Unmarshal(content, &known) != nil {
		return state{Kept: map[string]kept{}, Lost: true}, nil
	}
	if known.Kept == nil {
		known.Kept = map[string]kept{}
	}
	return known, nil
}

func (s state) save(root *os.Root) error {
	content, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if err := writeWhole(root, stateName+unfinished, content); err != nil {
		return fmt.Errorf("remember which folders this computer keeps: %w", err)
	}
	return root.Rename(stateName+unfinished, stateName)
}

func writeWhole(root *os.Root, name string, content []byte) error {
	file, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, privateFile)
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	return errors.Join(err, file.Sync(), file.Close())
}

func usable(wanted []nodelink.WantedFolder) []nodelink.WantedFolder {
	fine := []nodelink.WantedFolder{}
	for _, folder := range wanted[:min(len(wanted), mostFolders)] {
		id, err := uuid.Parse(folder.ID)
		if err != nil || len(folder.Name) > longestName || len(folder.Joining) > longestName {
			continue
		}
		folder.ID = id.String()
		folder.Peers = slices.DeleteFunc(slices.Clone(folder.Peers[:min(len(folder.Peers), mostPeers)]), func(peer nodelink.FolderPeer) bool {
			return !nodelink.IsFolderEngineID(peer.EngineID) || len(peer.Name) > longestName
		})
		fine = append(fine, folder)
	}
	return fine
}
