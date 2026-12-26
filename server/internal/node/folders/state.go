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
	Kept      map[string]string       `json:"kept"`
	ListensAt netip.AddrPort          `json:"listensAt"`
}

func readState(root *os.Root) (state, error) {
	kept := state{Kept: map[string]string{}}
	content, err := root.ReadFile(stateName)
	if errors.Is(err, fs.ErrNotExist) {
		return kept, nil
	}
	if err == nil {
		err = json.Unmarshal(content, &kept)
	}
	if err != nil {
		return state{}, fmt.Errorf("read which folders this computer keeps: %w", err)
	}
	if kept.Kept == nil {
		kept.Kept = map[string]string{}
	}
	return kept, nil
}

func (s state) save(root *os.Root) error {
	content, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if err := root.WriteFile(stateName+unfinished, content, privateFile); err != nil {
		return fmt.Errorf("remember which folders this computer keeps: %w", err)
	}
	return root.Rename(stateName+unfinished, stateName)
}

func usable(wanted []nodelink.WantedFolder) []nodelink.WantedFolder {
	fine := []nodelink.WantedFolder{}
	for _, folder := range wanted[:min(len(wanted), mostFolders)] {
		id, err := uuid.Parse(folder.ID)
		if err != nil || len(folder.Name) > longestName {
			continue
		}
		folder.ID = id.String()
		folder.Peers = slices.DeleteFunc(slices.Clone(folder.Peers[:min(len(folder.Peers), mostPeers)]), func(peer nodelink.FolderPeer) bool {
			return !isEngineID(peer.EngineID) || len(peer.Name) > longestName
		})
		fine = append(fine, folder)
	}
	return fine
}
