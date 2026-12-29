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

func (s *Service) needPhoneToPlace(ctx context.Context, name string, held []store.ListFolderComputersRow, places []chosenPlace) error {
	var added, lines []string
	for _, place := range places {
		isHeld := slices.ContainsFunc(held, func(computer store.ListFolderComputersRow) bool {
			return computer.NodeID == place.nodeID && computer.Path == place.path
		})
		if !isHeld {
			added = append(added, place.nodeID, place.path)
			lines = append(lines, core.NameOf(ctx, s.dependencies.Devices, place.nodeID)+": "+place.path)
		}
	}
	if len(added) == 0 {
		return nil
	}
	return s.dependencies.Consents.Need(ctx, core.Consent{
		Kind: placeConsent, Subject: []any{name, added}, Detail: strings.Join(lines, "\n"),
		Says: wording.Say("Keep the files of the synced folder %s the same on these computers", name),
	})
}
