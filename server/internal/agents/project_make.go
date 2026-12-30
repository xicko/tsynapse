package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	makeProjectAction = "agent.project.make"
	newFolderConsent  = "agent.folder"
	newFolderTimeout  = 15 * time.Second
)

var (
	errSeveralInFolder = errors.New("this folder has several repositories, choose one of them or a new folder")
	errNoFolderThere   = errors.New("the computer does not know this folder, or agents may not work in it")
	errCannotMake      = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "make a folder"))
)

type takenFolderError struct{ name string }

func (e takenFolderError) Error() string {
	return fmt.Sprintf("this folder already belongs to the project “%s”", e.name)
}

type MakeProjectInput struct {
	Body struct {
		Name       string `json:"name" minLength:"1" maxLength:"200"`
		NodeID     string `json:"nodeId" minLength:"1" maxLength:"64"`
		Directory  string `json:"directory" minLength:"1" maxLength:"1000" doc:"The full path of the folder of the project"`
		New        bool   `json:"new,omitempty" doc:"Make the folder. Refused when something is there already. Without it the folder has to be there"`
		Repository bool   `json:"repository,omitempty" doc:"Begin a Git repository in the new folder"`
	}
}

type AgentProjectMade struct {
	Project   AgentProject `json:"project" doc:"It is not in the list before the first session"`
	NodeID    string       `json:"nodeId"`
	Directory string       `json:"directory" doc:"Where the first session of the project starts"`
}

func (s *Service) makeProject(ctx context.Context, input *MakeProjectInput) (*core.Output[AgentProjectMade], error) {
	wanted := input.Body
	name := shorten.Line(wanted.Name, titleLimit)
	if name == "" {
		return nil, blank("body.name")
	}
	if wanted.New {
		if err := s.needPhoneForFolder(ctx, wanted.NodeID, wanted.Directory); err != nil {
			return nil, problem(err)
		}
	}
	found, err := s.siteForProject(ctx, input)
	if err != nil {
		return nil, problem(err)
	}
	projectID, err := s.foundProject(ctx, name, found)
	s.recordProject(ctx, makeProjectAction, projectID, err)
	if err != nil {
		return nil, problem(err)
	}
	answer, err := s.answerWithProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	return &core.Output[AgentProjectMade]{Body: AgentProjectMade{Project: answer.Body, NodeID: found.nodeID, Directory: found.directory}}, nil
}

func (s *Service) needPhoneForFolder(ctx context.Context, nodeID, folder string) error {
	if caller, _ := identity.FromContext(ctx); caller.DeviceID == nodeID {
		return nil
	}
	return s.consents.Need(ctx, core.Consent{
		Kind: newFolderConsent, Subject: []any{nodeID, folder},
		Says: wording.Say("Make the folder %s on %s", folder, core.NameOf(ctx, s.devices, nodeID)),
	})
}

func (s *Service) siteForProject(ctx context.Context, input *MakeProjectInput) (site, error) {
	wanted := input.Body
	if wanted.New {
		if err := isFree(ctx, s.queries, site{nodeID: wanted.NodeID, main: storable(wanted.Directory)}); err != nil {
			return site{}, err
		}
		return s.makeFolder(ctx, wanted.NodeID, nodelink.AgentNewFolder{Folder: wanted.Directory, Repository: wanted.Repository})
	}
	directory := storable(wanted.Directory)
	sites, err := s.sitesOf(ctx, placesPatience, wanted.NodeID, []string{directory})
	if err != nil {
		return site{}, core.NodeError(err)
	}
	if len(sites) == 0 || sites[0].kind == nodelink.PlaceGone {
		return site{}, errNoFolderThere
	}
	if sites[0].kind == nodelink.PlaceSeveral {
		return site{}, errSeveralInFolder
	}
	return sites[0], nil
}

func (s *Service) makeFolder(ctx context.Context, nodeID string, wanted nodelink.AgentNewFolder) (site, error) {
	var made nodelink.AgentFolderMade
	err := s.call(ctx, newFolderTimeout, nodeID, nodelink.MethodAgentMakeFolder, wanted, &made)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return site{}, errCannotMake
	}
	if err != nil {
		return site{}, core.NodeError(err)
	}
	folder := storable(made.Folder)
	if path.Base(strings.ReplaceAll(folder, `\`, "/")) != path.Base(strings.ReplaceAll(storable(wanted.Folder), `\`, "/")) || len(folder) > folderLimit {
		return site{}, core.NodeError(nodelink.Errorf(nodelink.CodeInternal, "the computer made another folder"))
	}
	kind := nodelink.PlaceFolder
	if wanted.Repository {
		kind = nodelink.PlaceRepository
	}
	return site{nodeID: nodeID, directory: folder, kind: kind, main: folder, toldAt: new(s.now())}, nil
}

func (s *Service) foundProject(ctx context.Context, name string, found site) (projectID uuid.UUID, err error) {
	err = s.arrange(ctx, func(ctx context.Context, made *arrangement) error {
		if err := isFree(ctx, made.queries, found); err != nil {
			return err
		}
		project, err := made.projectOf(ctx, found)
		if err != nil {
			return err
		}
		if err := made.keepNewFolder(ctx, found, project.ID); err != nil {
			return err
		}
		named := project
		named.Title, named.Hidden = name, false
		projectID = project.ID
		return made.save(ctx, project, named)
	})
	return projectID, err
}

func isFree(ctx context.Context, queries *store.Queries, found site) error {
	rows, err := queries.FindAgentProjectKeys(ctx, found.keys())
	if err != nil {
		return fmt.Errorf("look for a project: %w", err)
	}
	for _, row := range rows {
		inUse, err := queries.GetAgentProjectInUse(ctx, row.ProjectID)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
		case err != nil:
			return fmt.Errorf("read a project: %w", err)
		default:
			return takenFolderError{name: inUse}
		}
	}
	return nil
}

func (a *arrangement) makeFor(ctx context.Context, session store.AgentSession, wanted wishes) error {
	project, err := a.create(ctx, projectOfFolder, wanted.newProject, "")
	if err != nil {
		return err
	}
	return a.moveTo(ctx, session, project.ID.String(), wanted.mayLead)
}

func (s *Service) wishForProject(wanted *wishes, name string) error {
	if wanted.project != nil || wanted.role != nil {
		return huma.Error422UnprocessableEntity("a session moves to a new project or to one that is there, not both")
	}
	named := shorten.Line(name, titleLimit)
	if named == "" {
		return blank("body.newProject")
	}
	wanted.newProject, wanted.role = named, new(roleManager)
	return nil
}
