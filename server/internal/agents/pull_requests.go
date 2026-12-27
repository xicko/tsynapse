package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	pullRequestsTimeout = 12 * time.Second
	allComputersTimeout = 18 * time.Second
	authorLimit         = 100
	gitHubCursorMax     = 500

	noComputer    = "no_computer"
	olderComputer = "older_computer"
)

var gitHubObstacles = []string{
	nodelink.PullRequestUnreachable, nodelink.ObstacleSlow,
	nodelink.PullRequestSignedOut, nodelink.PullRequestNoProgram, olderComputer, nodelink.PullRequestNoAccess,
	nodelink.ObstacleNoGit, nodelink.ObstacleUnreadable, nodelink.ObstacleAbove, nodelink.ObstacleNoFolder,
	nodelink.ObstacleNoRepository, nodelink.PullRequestNoRemote, nodelink.PullRequestOtherHost, noComputer,
}

type ProjectPullRequestsInput struct {
	ProjectPathInput
	Limit  int    `query:"limit" minimum:"1" maximum:"50" default:"30" doc:"How many pull requests to return"`
	Cursor string `query:"cursor" maxLength:"500" doc:"The nextCursor of the previous page"`
}

type AgentPullRequestList struct {
	Obstacle   string                 `json:"obstacle,omitempty" enum:"signed_out,no_program,older_computer,no_access,unreachable,no_git,slow,unreadable,above,no_folder,no_repository,no_remote,other_host,no_computer" doc:"Why the pull requests are not known. The one that is the easiest to solve, when several computers have the project. no_computer means that none of them is connected"`
	NodeID     string                 `json:"nodeId,omitempty" doc:"The computer that asked GitHub, or the one with the obstacle"`
	Total      int64                  `json:"total" doc:"How many are open, also those on other pages"`
	Items      []AgentOpenPullRequest `json:"items" nullable:"false" doc:"The last changed first"`
	NextCursor string                 `json:"nextCursor,omitempty" doc:"Absent on the last page"`
}

type AgentOpenPullRequest struct {
	AgentPullRequest

	Branch    string    `json:"branch" doc:"The branch with the change"`
	Author    string    `json:"author,omitempty" doc:"The account that opened it. Missing when that account is gone"`
	ChangedAt time.Time `json:"changedAt"`
	Added     int64     `json:"added" doc:"Lines"`
	Removed   int64     `json:"removed"`
}

type projectFolder struct{ nodeID, folder string }

func (s *Service) registerPullRequests(api huma.API) {
	s.registerGitHubChanges(api)
	s.registerRepairs(api)
	huma.Register(api, core.Operation("get-agent-project-pull-request", http.MethodGet, "/agent-projects/{projectId}/pull-requests/{number}", tag, "Read a pull request with its checks, commits and comments", http.StatusOK), s.readPullRequest)
	huma.Register(api, core.Operation("list-agent-project-pull-request-files", http.MethodGet, "/agent-projects/{projectId}/pull-requests/{number}/files", tag, "List the changed files of a pull request with their lines", http.StatusOK), s.listPullRequestFiles)
	huma.Register(api, core.Operation("list-agent-project-pull-requests", http.MethodGet, "/agent-projects/{projectId}/pull-requests", tag, "List the open pull requests of a project, which one of its computers asks GitHub for", http.StatusOK), s.listPullRequests)
}

func (s *Service) listPullRequests(ctx context.Context, input *ProjectPullRequestsInput) (*PrivateOutput[AgentPullRequestList], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	projectID, err := projectIDFrom(input.ProjectID)
	if err != nil {
		return nil, err
	}
	found, at, obstacle, err := askProject[nodelink.AgentPullRequests](ctx, s, projectID, nodelink.MethodAgentPullRequests, func(folder string) any {
		return nodelink.AgentPullRequestsAsk{Directory: folder, Limit: input.Limit, After: input.Cursor}
	})
	if err != nil {
		return nil, err
	}
	list := AgentPullRequestList{Obstacle: obstacle, NodeID: at.nodeID, Items: []AgentOpenPullRequest{}}
	if obstacle == "" {
		list.fill(found, input.Limit)
	}
	return &PrivateOutput[AgentPullRequestList]{CacheControl: privateAnswer, Body: list}, nil
}

func (l *AgentPullRequestList) fill(found nodelink.AgentPullRequests, limit int) {
	l.Total = max(found.Total, 0)
	if len(found.Next) <= gitHubCursorMax {
		l.NextCursor = found.Next
	}
	for _, one := range found.Items[:min(len(found.Items), limit)] {
		if !strings.HasPrefix(one.URL, pullRequestHost) {
			continue
		}
		l.Items = append(l.Items, toOpenPullRequest(one))
	}
}

func toOpenPullRequest(one nodelink.AgentOpenPullRequest) AgentOpenPullRequest {
	return AgentOpenPullRequest{
		AgentPullRequest: *toPullRequest(one.AgentPullRequest), Branch: shorten.To(one.Branch, branchLimit), Author: shorten.To(one.Author, authorLimit),
		ChangedAt: one.ChangedAt, Added: max(one.Added, 0), Removed: max(one.Removed, 0),
	}
}

func askProject[T interface{ Met() string }](ctx context.Context, s *Service, projectID uuid.UUID, method string, askAt func(folder string) any) (found T, from projectFolder, obstacle string, err error) {
	var none T
	places, err := s.placesOfProject(ctx, projectID)
	if err != nil {
		return none, projectFolder{}, "", err
	}
	ctx, cancel := context.WithTimeout(ctx, allComputersTimeout)
	defer cancel()
	obstacle = noComputer
	settled := ""
	for _, at := range places {
		if at.nodeID == settled || !s.isLinked(at.nodeID) {
			continue
		}
		var answer T
		err := s.call(ctx, pullRequestsTimeout, at.nodeID, method, askAt(at.folder), &answer)
		if nodelink.HasCode(err, nodelink.CodeNotFound) {
			return none, at, "", core.NodeError(err)
		}
		met := answer.Met()
		if err != nil {
			met = s.obstacleAt(at.nodeID, err)
		}
		if met == "" {
			return answer, at, "", nil
		}
		met = known(met, gitHubObstacles, nodelink.PullRequestUnreachable)
		if met != nodelink.ObstacleNoFolder {
			settled = at.nodeID
		}
		if slices.Index(gitHubObstacles, met) < slices.Index(gitHubObstacles, obstacle) {
			from, obstacle = at, met
		}
	}
	return none, from, obstacle, nil
}

func (s *Service) obstacleAt(nodeID string, err error) string {
	switch {
	case errors.Is(err, nodelink.ErrDisconnected):
		return noComputer
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return olderComputer
	case nodelink.HasCode(err, nodelink.CodeForbidden):
		return nodelink.ObstacleAbove
	}
	s.logger.Warn("a computer did not ask GitHub", "node", nodeID, "error", err)
	return nodelink.PullRequestUnreachable
}

func (s *Service) placesOfProject(ctx context.Context, projectID uuid.UUID) ([]projectFolder, error) {
	rows, err := s.queries.FindAgentProjects(ctx, []uuid.UUID{projectID})
	if err != nil {
		return nil, fmt.Errorf("read a project: %w", err)
	}
	if len(rows) == 0 {
		return nil, problem(errUnknownProject)
	}
	folders, err := s.queries.ListAgentProjectFolders(ctx, []uuid.UUID{projectID})
	if err != nil {
		return nil, fmt.Errorf("list the folders of a project: %w", err)
	}
	places := make([]projectFolder, 0, len(folders))
	for _, folder := range folders {
		places = append(places, projectFolder{nodeID: folder.NodeID, folder: folder.Main})
	}
	return places, nil
}
