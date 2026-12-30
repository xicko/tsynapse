package agents

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

type crewComputer struct {
	nodeID    string
	name      string
	folder    string
	kind      string
	providers []nodelink.AgentProvider
	isLinked  bool
	isSilent  bool
	clearance int
	refusal   string
	crewRoom
}

func (c *crewComputer) holdsRepository() bool {
	return c.kind != nodelink.PlaceFolder
}

func (c *crewComputer) takesWorkers() bool {
	return c.isLinked && !c.isSilent && c.folder != "" && len(c.providers) > 0
}

func (s *Service) crewComputers(ctx context.Context, asking seat) ([]crewComputer, error) {
	places, err := s.queries.ListAgentProjectPlaces(ctx, asking.project.ID)
	if err != nil {
		return nil, fmt.Errorf("list the folders of a project: %w", err)
	}
	linked := s.nodes.WithCapability(nodelink.CapabilityAgent)
	nodeIDs := slices.Clone(linked)
	for _, place := range places {
		if !slices.Contains(nodeIDs, place.NodeID) {
			nodeIDs = append(nodeIDs, place.NodeID)
		}
	}
	computers := make([]crewComputer, len(nodeIDs))
	for index, nodeID := range nodeIDs {
		computers[index] = crewComputer{nodeID: nodeID, name: s.computer(ctx, nodeID), isLinked: slices.Contains(linked, nodeID)}
		for _, place := range places {
			if place.NodeID == nodeID {
				computers[index].folder, computers[index].kind = place.Main, place.Kind
				break
			}
		}
		if nodeID == asking.session.NodeID {
			computers[index].prefer(places, asking.session.Directory)
		}
	}
	slices.SortFunc(computers, byName)
	return computers, nil
}

func byName(left, right crewComputer) int {
	return cmp.Or(strings.Compare(left.name, right.name), strings.Compare(left.nodeID, right.nodeID))
}

func (c *crewComputer) prefer(places []store.ListAgentProjectPlacesRow, directory string) {
	for _, place := range places {
		ours, theirs := folderPath(directory), folderPath(place.Main)
		if place.NodeID == c.nodeID && (ours == theirs || strings.HasPrefix(ours, theirs+"/")) {
			c.folder, c.kind = place.Main, place.Kind
			return
		}
	}
}

func (s *Service) study(ctx context.Context, asking seat, computer *crewComputer) error {
	var group sync.WaitGroup
	var load *nodelink.AgentLoad
	var isMute bool
	group.Go(func() { load, isMute = s.loadOf(ctx, computer.nodeID) })
	err := s.lookAt(ctx, asking, computer)
	group.Wait()
	computer.load, computer.isMute = load, isMute
	computer.isPaused = computer.isPaused || load != nil && load.Limit != nil && load.Limit.Percent == 0
	return err
}

func (s *Service) lookAt(ctx context.Context, asking seat, computer *crewComputer) error {
	var group sync.WaitGroup
	var failure error
	group.Go(func() {
		var answer nodelink.AgentProviders
		if s.call(ctx, listTimeout, computer.nodeID, nodelink.MethodAgentList, struct{}{}, &answer) != nil {
			computer.isSilent = true
			return
		}
		computer.providers = answer.Providers
	})
	if computer.folder == "" && asking.project.Repository != "" {
		group.Go(func() { failure = s.findRepository(ctx, asking.project, computer) })
	}
	group.Wait()
	return failure
}

func (s *Service) findRepository(ctx context.Context, project store.AgentProject, computer *crewComputer) error {
	var known nodelink.AgentFolders
	if s.call(ctx, listTimeout, computer.nodeID, nodelink.MethodAgentFolders, struct{}{}, &known) != nil {
		return nil
	}
	var folders []string
	for _, folder := range known.Folders[:min(len(known.Folders), mostFolders)] {
		if folder.Path != "" && len(folder.Path) <= folderLimit {
			folders = append(folders, folder.Path)
		}
	}
	for batch := range slices.Chunk(folders, nodelink.MostAgentPlaces) {
		sites, err := s.sitesOf(ctx, placesPatience, computer.nodeID, batch)
		if err != nil {
			return nil
		}
		found, isFound, err := s.siteIn(ctx, project, sites)
		if err != nil || !isFound {
			if err != nil {
				return err
			}
			continue
		}
		if err := s.settleAll(ctx, []site{found}); err != nil {
			return err
		}
		computer.folder, computer.kind = found.main, found.kind
		return nil
	}
	return nil
}

func (s *Service) siteIn(ctx context.Context, project store.AgentProject, sites []site) (site, bool, error) {
	for _, found := range sites {
		if found.kind != nodelink.PlaceRepository || found.remote == "" || found.isApart {
			continue
		}
		owners, err := s.queries.FindAgentProjectKeys(ctx, found.keys()[:1])
		if err != nil {
			return site{}, false, fmt.Errorf("look for a project: %w", err)
		}
		if len(owners) == 1 && owners[0].ProjectID == project.ID {
			return found, true, nil
		}
	}
	return site{}, false, nil
}

func (s *Service) listCrewComputers(ctx context.Context, asking seat, _ struct{}) (string, error) {
	computers, err := s.crewComputers(ctx, asking)
	if err != nil {
		return "", err
	}
	failures, paused := make([]error, len(computers)), s.pausedNodes(ctx)
	var group sync.WaitGroup
	for index := range computers {
		computers[index].isPaused = slices.Contains(paused, computers[index].nodeID)
		if computers[index].isLinked {
			group.Go(func() { failures[index] = s.study(ctx, asking, &computers[index]) })
		}
	}
	group.Wait()
	if err := errors.Join(failures...); err != nil {
		return "", err
	}
	if err := s.countAgents(ctx, computers, asking.session.ID); err != nil {
		return "", err
	}
	if err := s.clearComputers(ctx, asking, computers); err != nil {
		return "", err
	}
	lines := []string{"Computers for the project " + projectName(asking.project) + ":"}
	for _, computer := range computers {
		line := "- " + computer.name
		if computer.nodeID == asking.session.NodeID {
			line += " (you work here)"
		}
		line += ": " + s.computerSays(computer)
		if computer.takesWorkers() {
			line += ". Now: " + computer.says() + computer.clearanceSays()
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n"), nil
}

func (c *crewComputer) clearanceSays() string {
	switch c.clearance {
	case ownerIsAsked:
		return ". The owner is asked whether workers of this project may start there"
	case ownerNotAsked:
		return ". The owner is asked before the first worker of this project starts there"
	case ownerRefused:
		return ". " + strings.TrimSuffix(c.refusal, ".")
	default:
		return ""
	}
}

func (s *Service) computerSays(computer crewComputer) string {
	switch {
	case !computer.isLinked:
		return "not connected, so no worker can start there now"
	case computer.isSilent:
		return "it does not answer at the moment"
	case computer.folder == "":
		return "no worker can start there, because this repository is not on it"
	}
	agents := make([]string, 0, len(computer.providers))
	for _, provider := range computer.providers {
		agents = append(agents, provider.Name+s.troubleOf(provider))
	}
	if len(agents) == 0 {
		return "no agent is installed there"
	}
	said := "a worker can start there, in " + computer.folder + ". Agents: " + strings.Join(agents, ", ")
	if !computer.holdsRepository() {
		said += ". It has no Git repository, so only one worker can change files there at a time"
	}
	return said
}

func (s *Service) troubleOf(provider nodelink.AgentProvider) string {
	if provider.Problem != "" {
		return " (not usable: " + shorten.Line(provider.Problem, detailLimit) + ")"
	}
	for _, limit := range provider.Limits {
		if limit.Used < fullyUsed {
			continue
		}
		if limit.ResetsAt == nil {
			return " (its usage limit is reached)"
		}
		if wait := limit.ResetsAt.Sub(s.now()); wait > 0 {
			return " (its usage limit is reached, for about " + roughly(wait).String() + ")"
		}
	}
	return ""
}

func (s *Service) computerNamed(ctx context.Context, asking seat, name string) (crewComputer, error) {
	computers, err := s.crewComputers(ctx, asking)
	if err != nil {
		return crewComputer{}, err
	}
	found := slices.DeleteFunc(computers, func(computer crewComputer) bool {
		return !strings.EqualFold(computer.name, name) && computer.nodeID != name
	})
	switch {
	case len(found) == 0:
		return crewComputer{}, crewRefusalError("There is no such computer for this project. Look at list_computers.")
	case len(found) > 1:
		return crewComputer{}, crewRefusalError("Several computers are called that. The owner can give them other names.")
	case !found[0].isLinked:
		return crewComputer{}, crewRefusalError(found[0].name + " is not connected now.")
	}
	found[0].isPaused = slices.Contains(s.pausedNodes(ctx), found[0].nodeID)
	if err := s.study(ctx, asking, &found[0]); err != nil {
		return crewComputer{}, err
	}
	if found[0].isSilent || found[0].folder == "" {
		return crewComputer{}, crewRefusalError(found[0].name + ": " + s.computerSays(found[0]) + ".")
	}
	return found[0], nil
}
