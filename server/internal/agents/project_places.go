package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	placesPatience  = 10 * time.Second
	startPatience   = 3 * time.Second
	placesKeptFor   = 24 * time.Hour
	placesInterval  = time.Hour
	mostPlacesAsked = 1000
	repositoryLimit = 500
)

func (s *Service) keepPlaced(ctx context.Context) {
	ticker := time.NewTicker(placesInterval)
	defer ticker.Stop()
	for {
		if err := s.placeAll(ctx); err != nil && ctx.Err() == nil {
			s.logger.Error("find the projects of agent sessions", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-s.projectsMoved:
		}
	}
}

func (s *Service) placeAll(ctx context.Context) error {
	failures := []error{s.placeUnplaced(ctx)}
	for _, nodeID := range s.nodes.WithCapability(nodelink.CapabilityAgent) {
		if err := s.askPlaces(ctx, nodeID); err != nil {
			failures = append(failures, fmt.Errorf("ask computer %s for its folders: %w", nodeID, err))
		}
	}
	return errors.Join(failures...)
}

func (s *Service) placeUnplaced(ctx context.Context) error {
	return s.arrange(ctx, func(ctx context.Context, made *arrangement) error {
		folders, err := made.queries.ListAgentFoldersWithoutProject(ctx)
		if err != nil {
			return fmt.Errorf("list folders without a project: %w", err)
		}
		for _, folder := range folders {
			if err := made.settle(ctx, site{nodeID: folder.NodeID, directory: folder.Directory}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) askPlaces(ctx context.Context, nodeID string) error {
	folders, err := s.queries.ListAgentFoldersToAskFor(ctx, store.ListAgentFoldersToAskForParams{
		NodeID: nodeID, ToldBefore: s.now().Add(-placesKeptFor), RowLimit: mostPlacesAsked,
	})
	if err != nil {
		return fmt.Errorf("list the folders of a computer: %w", err)
	}
	for batch := range slices.Chunk(folders, nodelink.MostAgentPlaces) {
		sites, err := s.sitesOf(ctx, placesPatience, nodeID, batch)
		if isAway(err) || errors.As(err, new(*nodelink.Error)) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := s.settleAll(ctx, sites); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) settleAll(ctx context.Context, sites []site) error {
	return s.arrange(ctx, func(ctx context.Context, made *arrangement) error {
		for _, found := range sites {
			if err := made.settle(ctx, found); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) sitesOf(ctx context.Context, patience time.Duration, nodeID string, folders []string) ([]site, error) {
	var answer nodelink.AgentPlaces
	err := s.call(ctx, patience, nodeID, nodelink.MethodAgentPlaces, nodelink.AgentPlacesAsk{Folders: folders}, &answer)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return s.guessSites(ctx, patience, nodeID, folders)
	}
	if err != nil {
		return nil, err
	}
	now := s.now()
	var sites []site
	for _, told := range answer.Places {
		if slices.Contains(folders, told.Folder) && isPlace(told) {
			sites = append(sites, site{
				nodeID: nodeID, directory: told.Folder, kind: told.Kind, main: storable(told.Main), remote: storable(told.Remote), isApart: told.Apart, toldAt: &now,
			})
		}
	}
	return sites, nil
}

func isPlace(told nodelink.AgentPlace) bool {
	switch told.Kind {
	case nodelink.PlaceSeveral, nodelink.PlaceGone:
		return true
	case nodelink.PlaceRepository, nodelink.PlaceFolder:
		return told.Main != "" && len(told.Main) <= folderLimit && len(told.Remote) <= repositoryLimit
	default:
		return false
	}
}

func (s *Service) guessSites(ctx context.Context, patience time.Duration, nodeID string, folders []string) ([]site, error) {
	var answer nodelink.AgentFolders
	if err := s.call(ctx, patience, nodeID, nodelink.MethodAgentFolders, struct{}{}, &answer); err != nil && !nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, err
	}
	sites := make([]site, 0, len(folders))
	for _, folder := range folders {
		sites = append(sites, guessSite(nodeID, folder).among(answer.Folders))
	}
	return sites, nil
}

func (p site) among(repositories []nodelink.AgentFolder) site {
	ours, around, holdsOne := folderPath(p.main), "", false
	for _, repository := range repositories {
		theirs := folderPath(repository.Path)
		switch {
		case theirs == "" || len(repository.Path) > folderLimit:
		case ours == theirs || strings.HasPrefix(ours, theirs+"/"):
			if len(theirs) > len(folderPath(around)) {
				around = repository.Path
			}
		case strings.HasPrefix(theirs, ours+"/"):
			holdsOne = true
		}
	}
	switch {
	case around != "":
		p.main = storable(around)
	case holdsOne:
		p.kind, p.main = nodelink.PlaceSeveral, ""
	}
	return p
}

func (s *Service) sitesFor(ctx context.Context, targets []AgentTarget) []site {
	folders := map[string][]string{}
	for _, target := range targets {
		if target.Question {
			continue
		}
		nodeID, directory := storable(target.NodeID), storable(target.Directory)
		if !slices.Contains(folders[nodeID], directory) && !s.knowsFolder(ctx, nodeID, directory) {
			folders[nodeID] = append(folders[nodeID], directory)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, startPatience)
	defer cancel()
	var group sync.WaitGroup
	var mutex sync.Mutex
	var sites []site
	for nodeID, unknown := range folders {
		if !s.isLinked(nodeID) {
			continue
		}
		group.Go(func() {
			found, err := s.sitesOf(ctx, startPatience, nodeID, unknown)
			if err != nil {
				s.logger.Warn("a computer did not tell where a new agent session belongs", "node", nodeID, "error", err)
			}
			mutex.Lock()
			defer mutex.Unlock()
			sites = append(sites, found...)
		})
	}
	group.Wait()
	return sites
}

func (s *Service) knowsFolder(ctx context.Context, nodeID, directory string) bool {
	_, err := s.queries.GetAgentProjectFolder(ctx, store.GetAgentProjectFolderParams{NodeID: nodeID, Directory: directory})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.logger.Warn("read where a folder belongs", "node", nodeID, "error", err)
	}
	return err == nil
}

func siteOf(sites []site, session store.AgentSession) site {
	index := slices.IndexFunc(sites, func(found site) bool { return found.nodeID == session.NodeID && found.directory == session.Directory })
	if index < 0 {
		return site{nodeID: session.NodeID, directory: session.Directory}
	}
	return sites[index]
}
