package folders

import (
	"context"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/folders/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const placeConsent = "folder.place"

func (s *Service) needPhoneToPlace(ctx context.Context, folder store.Folder, held []store.ListFolderComputersRow, leaving []string, places []chosenPlace) error {
	isNew := false
	var together, lines []string
	add := func(nodeID, path string) {
		together = append(together, nodeID, path)
		lines = append(lines, core.NameOf(ctx, s.dependencies.Devices, nodeID)+": "+path)
	}
	for _, computer := range held {
		if !slices.Contains(leaving, computer.NodeID) {
			add(computer.NodeID, computer.Path)
		}
	}
	for _, place := range places {
		add(place.nodeID, place.path)
		isNew = isNew || !slices.ContainsFunc(held, func(computer store.ListFolderComputersRow) bool {
			return computer.NodeID == place.nodeID && computer.Path == place.path
		})
	}
	if !isNew {
		return nil
	}
	return s.dependencies.Consents.Need(ctx, core.Consent{
		Kind: placeConsent, Subject: []any{folder.ID, folder.Name, together}, Detail: strings.Join(lines, "\n"),
		Says: wording.Say("Keep the files of the synced folder %s the same on these computers", folder.Name),
	})
}
