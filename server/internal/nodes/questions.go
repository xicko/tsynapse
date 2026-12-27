package nodes

import (
	"context"
	"slices"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func questionKey(nodeID string) string {
	return "question:" + nodeID
}

func (g givers) mayExist() bool {
	return !g.areNobody() && (g.areKnownByID() || g.group != "" || !g.manyLogins)
}

func (s *Service) askAbout(ctx context.Context, nodeID string, withheld []WithheldCapability) {
	if len(withheld) == 0 || !s.trust.from.mayExist() {
		return
	}
	row, err := s.queries.FindNode(ctx, nodeID)
	if err != nil {
		s.dependencies.Logger.Error("read what the owner was asked about a node", "node", nodeID, "error", err)
		return
	}
	var names []string
	var wishes []wording.Text
	for _, wish := range withheld {
		names = append(names, wish.Capability)
		wishes = append(wishes, permissions[nodelink.Capability(wish.Capability)])
	}
	if !s.remember(ctx, row, names...) {
		return
	}
	err = s.dependencies.Push.Send(ctx, core.Message{
		Title:           wording.Say("%s asks for your permission", s.nameOf(ctx, row)),
		Body:            wording.Say("It wants to %s.", wording.Listed(wishes)),
		Category:        core.CategoryComputers,
		Key:             questionKey(nodeID),
		Data:            map[string]string{"deviceId": nodeID},
		ExcludeDeviceID: nodeID,
		OnlyPushed:      true,
	})
	if err != nil {
		s.dependencies.Logger.Error("ask what a node may do", "node", nodeID, "error", err)
	}
}

func (s *Service) remember(ctx context.Context, row store.Node, capabilities ...string) bool {
	fresh := slices.DeleteFunc(slices.Clone(capabilities), func(capability string) bool {
		return slices.Contains(row.AskedAbout, capability)
	})
	if len(fresh) == 0 {
		return false
	}
	asked := store.RememberQuestionsParams{ID: row.ID, AskedAbout: append(row.AskedAbout, fresh...)}
	if err := s.queries.RememberQuestions(ctx, asked); err != nil {
		s.dependencies.Logger.Error("remember what the owner was asked about a node", "node", row.ID, "error", err)
		return false
	}
	return true
}
