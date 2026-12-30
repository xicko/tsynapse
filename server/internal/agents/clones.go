package agents

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	cloneAction  = "agent.project.clone"
	cloneConsent = "agent.clone"

	cloneWaits  = "waits"
	cloneGoes   = "goes"
	cloneIsDone = "done"
	cloneFailed = "failed"

	clonesAtOnce  = 2
	mostClones    = 50
	cloneKeptFor  = 24 * time.Hour
	cloneAnswerIn = nodelink.LongestClone + time.Minute
)

type AgentClone struct {
	ProjectID string    `json:"projectId" format:"uuid"`
	NodeID    string    `json:"nodeId"`
	Directory string    `json:"directory" doc:"The folder that the computer clones into"`
	State     string    `json:"state" enum:"waits,goes,done,failed" doc:"waits: another clone on this computer has to end first"`
	Problem   string    `json:"problem,omitempty" doc:"Why it failed. The computer then removed what it had begun" translate:"yes"`
	ChangedAt time.Time `json:"changedAt"`
}

type AgentCloneList struct {
	Items []AgentClone `json:"items" nullable:"false" doc:"In the order in which they were asked for. Kept for a day, and only while the hub runs"`
}

type WantedClone struct {
	ProjectID string `json:"projectId" format:"uuid"`
	Directory string `json:"directory" minLength:"1" maxLength:"1000" doc:"The full path of the new folder. It has to lie in a folder where agents may work"`
}

type CloneProjectsInput struct {
	Body struct {
		NodeID   string        `json:"nodeId" minLength:"1" maxLength:"64"`
		Projects []WantedClone `json:"projects" nullable:"false" minItems:"1" maxItems:"50"`
	}
}

type clone struct {
	shown   AgentClone
	address string
	asker   identity.Caller
}

type cloneBoard struct {
	mutex  sync.Mutex
	clones []*clone
	moved  chan struct{}
}

func newCloneBoard() *cloneBoard {
	return &cloneBoard{moved: make(chan struct{}, 1)}
}

func (b *cloneBoard) ring() {
	select {
	case b.moved <- struct{}{}:
	default:
	}
}

func (b *cloneBoard) add(wanted []*clone) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	for _, one := range wanted {
		isSame := func(known *clone) bool {
			return known.shown.NodeID == one.shown.NodeID && known.shown.Directory == one.shown.Directory
		}
		if place := slices.IndexFunc(b.clones, isSame); place >= 0 {
			if b.clones[place].isOpen() {
				continue
			}
			b.clones = slices.Delete(b.clones, place, place+1)
		}
		b.clones = append(b.clones, one)
	}
	b.ring()
}

func (c *clone) isOpen() bool {
	return c.shown.State == cloneWaits || c.shown.State == cloneGoes
}

func (b *cloneBoard) begin(now time.Time) []*clone {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.clones = slices.DeleteFunc(b.clones, func(one *clone) bool {
		return !one.isOpen() && now.Sub(one.shown.ChangedAt) > cloneKeptFor
	})
	going := map[string]int{}
	for _, one := range b.clones {
		if one.shown.State == cloneGoes {
			going[one.shown.NodeID]++
		}
	}
	var begun []*clone
	for _, one := range b.clones {
		if one.shown.State == cloneWaits && going[one.shown.NodeID] < clonesAtOnce {
			going[one.shown.NodeID]++
			one.shown.State, one.shown.ChangedAt = cloneGoes, now
			begun = append(begun, one)
		}
	}
	return begun
}

func (b *cloneBoard) end(one *clone, problem string, now time.Time) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	one.shown.State, one.shown.Problem, one.shown.ChangedAt = cloneIsDone, problem, now
	if problem != "" {
		one.shown.State = cloneFailed
	}
	b.ring()
}

func (b *cloneBoard) list() []AgentClone {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	shown := make([]AgentClone, 0, len(b.clones))
	for _, one := range b.clones {
		shown = append(shown, one.shown)
	}
	return shown
}

func (s *Service) keepCloning(ctx context.Context) {
	var group sync.WaitGroup
	defer group.Wait()
	for {
		for _, one := range s.clones.begin(s.now()) {
			group.Go(func() { s.cloneOne(ctx, one) })
		}
		s.events.Publish(events.AgentClonesUpdated, nil)
		select {
		case <-ctx.Done():
			return
		case <-s.clones.moved:
		}
	}
}

func (s *Service) cloneOne(ctx context.Context, one *clone) {
	var made nodelink.AgentFolderMade
	err := s.call(ctx, cloneAnswerIn, one.shown.NodeID, nodelink.MethodAgentClone, nodelink.AgentClone{Address: one.address, Folder: one.shown.Directory}, &made)
	problem := ""
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		problem = core.TooOld(core.ThisComputer, "clone a project")
	case err != nil:
		problem = explain(err)
	}
	outcome := core.Succeeded
	if err != nil {
		outcome = core.Failed
	}
	s.record(identity.WithCaller(ctx, one.asker), cloneAction, one.shown.ProjectID, outcome)
	s.clones.end(one, problem, s.now())
}

func (s *Service) listClones(context.Context, *core.Empty) (*core.Output[AgentCloneList], error) {
	return &core.Output[AgentCloneList]{Body: AgentCloneList{Items: s.clones.list()}}, nil
}

func (s *Service) cloneProjects(ctx context.Context, input *CloneProjectsInput) (*core.Output[AgentCloneList], error) {
	nodeID := input.Body.NodeID
	if !s.isLinked(nodeID) {
		return nil, core.NodeError(nodelink.ErrDisconnected)
	}
	wanted, err := s.wantedClones(ctx, nodeID, input.Body.Projects)
	if err != nil {
		return nil, problem(err)
	}
	if err := s.needPhoneToClone(ctx, nodeID, wanted); err != nil {
		return nil, err
	}
	s.clones.add(wanted)
	return s.listClones(ctx, nil)
}

func (s *Service) wantedClones(ctx context.Context, nodeID string, projects []WantedClone) ([]*clone, error) {
	asker, _ := identity.FromContext(ctx)
	wanted := make([]*clone, 0, min(len(projects), mostClones))
	seen := map[string]bool{}
	for _, project := range projects {
		id, err := projectIDFrom(project.ProjectID)
		if err != nil {
			return nil, err
		}
		if seen[project.Directory] {
			return nil, huma.Error422UnprocessableEntity("two projects cannot share a folder")
		}
		seen[project.Directory] = true
		address, err := s.addressOfProject(ctx, id)
		if err != nil {
			return nil, err
		}
		wanted = append(wanted, &clone{address: address, asker: asker, shown: AgentClone{
			ProjectID: id.String(), NodeID: nodeID, Directory: storable(project.Directory), State: cloneWaits, ChangedAt: s.now(),
		}})
	}
	return wanted, nil
}

func (s *Service) addressOfProject(ctx context.Context, id uuid.UUID) (string, error) {
	found, err := s.queries.FindAgentProjects(ctx, []uuid.UUID{id})
	switch {
	case err != nil:
		return "", fmt.Errorf("read a project: %w", err)
	case len(found) == 0:
		return "", errUnknownProject
	case found[0].Repository == "":
		return "", core.Problem(http.StatusConflict, "agents:no-address", "this project has no address that another computer could clone it from")
	}
	return found[0].Repository, nil
}

func (s *Service) needPhoneToClone(ctx context.Context, nodeID string, wanted []*clone) error {
	lines := make([]string, 0, len(wanted))
	for _, one := range wanted {
		lines = append(lines, one.address+": "+one.shown.Directory)
	}
	slices.SortFunc(lines, cmp.Compare)
	return s.consents.Need(ctx, core.Consent{
		Kind: cloneConsent, Subject: []any{nodeID, lines}, Detail: strings.Join(lines, "\n"),
		Says: wording.Say("Clone these projects on %s", core.NameOf(ctx, s.devices, nodeID)),
	})
}
