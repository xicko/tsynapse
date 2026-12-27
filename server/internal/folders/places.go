package folders

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const checkTimeout = 15 * time.Second

func (s *Service) places(ctx context.Context, folderID, name string, computers []FolderPlace, isHeld, joins bool) ([]chosenPlace, error) {
	checks, err := s.check(ctx, folderID, name, computers)
	if err != nil {
		return nil, err
	}
	chosen := make([]chosenPlace, 0, len(checks))
	var full []string
	for _, check := range checks {
		if check.Refusal != "" {
			return nil, core.Problem(409, refusedKind, fmt.Sprintf("On %s: %s", s.nameOf(ctx, check.NodeID), check.Refusal))
		}
		hasFiles := check.Files > 0 || check.More
		if hasFiles {
			full = append(full, s.nameOf(ctx, check.NodeID))
		}
		chosen = append(chosen, chosenPlace{nodeID: check.NodeID, path: check.Path, mayHoldFiles: hasFiles || check.Away && joins})
	}
	if !joins && (len(full) > 1 || len(full) > 0 && isHeld) {
		return nil, core.Problem(409, joinKind, fmt.Sprintf("there are files already on %s. They would come together with the others", strings.Join(full, ", ")))
	}
	return chosen, nil
}

func (s *Service) check(ctx context.Context, folderID, name string, computers []FolderPlace) ([]FolderCheck, error) {
	seen := map[string]bool{}
	for _, computer := range computers {
		if seen[computer.NodeID] {
			return nil, huma.Error422UnprocessableEntity("a computer can hold a folder only once")
		}
		seen[computer.NodeID] = true
	}
	trusted, err := s.whoIsTrusted(ctx)
	if err != nil {
		return nil, err
	}
	checks := make([]FolderCheck, len(computers))
	var group sync.WaitGroup
	for index, computer := range computers {
		if _, isTrusted := trusted[computer.NodeID]; !isTrusted {
			checks[index] = FolderCheck{NodeID: computer.NodeID, Path: computer.Path, Refusal: notTrusted}
			continue
		}
		group.Go(func() { checks[index] = s.ask(ctx, folderID, name, computer) })
	}
	group.Wait()
	return checks, ctx.Err()
}

func (s *Service) ask(ctx context.Context, folderID, name string, computer FolderPlace) FolderCheck {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	check := FolderCheck{NodeID: computer.NodeID, Path: computer.Path}
	if check.Path == "" {
		check.Path = nodelink.UsualFolderPath(name)
	}
	var place nodelink.FolderPlace
	err := s.dependencies.Nodes.Call(ctx, computer.NodeID, nodelink.MethodFoldersCheck, nodelink.FolderCheck{FolderID: folderID, Name: name, Path: computer.Path}, &place)
	switch {
	case errors.Is(err, nodelink.ErrDisconnected):
		check.Away = true
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		check.Refusal = "tsynapse on this computer is too old to sync folders"
	case err != nil:
		s.dependencies.Logger.Warn("a computer did not check a place for a folder", "node", computer.NodeID, "error", err)
		check.Refusal = "this computer did not answer"
	case computer.Again && place.Refusal != "" && place.FolderID != folderID:
		check.Refusal = "tsynapse on this computer is too old to add a folder again. Update it first"
	default:
		check.Path, check.Files, check.Bytes, check.More, check.Refusal = place.Path, max(0, place.Files), max(0, place.Bytes), place.More, place.Refusal
	}
	return check
}

func (s *Service) whoIsTrusted(ctx context.Context) (map[string]string, error) {
	trusted := map[string]string{}
	for _, nodeID := range s.dependencies.Nodes.WithCapability(nodelink.CapabilityFolders) {
		trusted[nodeID] = nodeID
	}
	nodes, err := s.trust.TrustedWith(ctx, nodelink.CapabilityFolders)
	if err != nil {
		return nil, fmt.Errorf("find who may sync folders: %w", err)
	}
	for _, node := range nodes {
		trusted[node.ID] = node.Name
	}
	return trusted, nil
}

func (s *Service) nameOf(ctx context.Context, nodeID string) string {
	if device, err := s.dependencies.Devices.Find(ctx, nodeID); err == nil {
		return device.DisplayName()
	}
	return nodeID
}
