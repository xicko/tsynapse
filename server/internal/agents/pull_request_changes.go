package agents

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	allowChangesAction = "agent.github.allow"
	takeChangesAction  = "agent.github.forbid"
	mergeAction        = "agent.github.merge"
	commentAction      = "agent.github.comment"

	gitHubRefused       = "refused"
	gitHubChangeTimeout = 18 * time.Second
)

var (
	mergeMethods    = []string{nodelink.MergeByCommit, nodelink.MergeBySquash, nodelink.MergeByRebase}
	mergeHindrances = []string{"ended", "draft", "moved", "conflicts", "behind", "blocked", "queue", "no_right", nodelink.MergeUnknown, gitHubRefused}
)

type GitHubChangesInput struct {
	NodeID string `path:"nodeId" maxLength:"200"`
	Body   struct {
		Allowed bool `json:"allowed" doc:"Only a device that may trust computers can turn this on, usually a phone"`
	}
}

type PullRequestPlace struct {
	NodeID    string `json:"nodeId" maxLength:"200" doc:"The computer that read the pull request"`
	Directory string `json:"directory" maxLength:"4096" doc:"The folder that the answer about the pull request named"`
}

type MergePullRequestInput struct {
	PullRequestPathInput
	Body struct {
		PullRequestPlace

		Head   string `json:"head" minLength:"1" maxLength:"100" doc:"The last commit that was looked at. Nothing is merged when there is a newer one"`
		Method string `json:"method" enum:"merge,squash,rebase"`
	}
}

type CommentOnPullRequestInput struct {
	PullRequestPathInput
	Body struct {
		PullRequestPlace

		Text string `json:"text" minLength:"1" maxLength:"16000" pattern:"\\S" patternDescription:"more than spaces" doc:"Markdown"`
	}
}

type AgentPullRequestDone struct {
	Hindrance string `json:"hindrance,omitempty" enum:"ended,draft,moved,conflicts,behind,blocked,queue,no_right,unknown,refused" doc:"Why it was not done. Missing when it was"`
	Said      string `json:"said,omitempty" doc:"The words of GitHub, when it refused"`
}

func (s *Service) UseGivers(givers core.Givers) {
	s.givers = givers
}

func (s *Service) UseTrust(trust core.Trust) {
	s.trust = trust
}

func (s *Service) registerGitHubChanges(api huma.API) {
	huma.Register(api, core.Operation("allow-github-changes", http.MethodPut, "/agent-github-changes/{nodeId}", tag, "Choose whether comments and merges may go to GitHub through a computer", http.StatusNoContent), s.allowGitHubChanges)
	huma.Register(api, core.Operation("merge-agent-project-pull-request", http.MethodPost, "/agent-projects/{projectId}/pull-requests/{number}/merge", tag, "Merge a pull request, unless a rule of GitHub or a newer commit holds it back", http.StatusOK), s.mergePullRequest)
	huma.Register(api, core.Operation("merge-agent-project-pull-request-when-ready", http.MethodPut, "/agent-projects/{projectId}/pull-requests/{number}/merge-when-ready", tag, "Merge a pull request by itself, once its checks pass and nobody asks for more", http.StatusOK), s.mergeWhenReady)
	huma.Register(api, core.Operation("merge-agent-project-pull-request-by-hand", http.MethodDelete, "/agent-projects/{projectId}/pull-requests/{number}/merge-when-ready", tag, "No longer merge a pull request by itself", http.StatusNoContent), s.mergeByHand)
	huma.Register(api, core.Operation("comment-agent-project-pull-request", http.MethodPost, "/agent-projects/{projectId}/pull-requests/{number}/comments", tag, "Write a comment on a pull request", http.StatusNoContent), s.commentOnPullRequest)
}

func (s *Service) allowGitHubChanges(ctx context.Context, input *GitHubChangesInput) (*core.Empty, error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	if !input.Body.Allowed {
		if err := s.queries.ForbidGitHubChanges(ctx, input.NodeID); err != nil {
			return nil, fmt.Errorf("take back changes on GitHub: %w", err)
		}
		if err := s.queries.LookAtAgentPullMergesOf(ctx, store.LookAtAgentPullMergesOfParams{Now: s.now(), NodeID: input.NodeID}); err != nil {
			return nil, fmt.Errorf("end the merges through a computer: %w", err)
		}
		s.expectMerges()
		s.record(ctx, takeChangesAction, input.NodeID, core.Succeeded)
		return &core.Empty{}, nil
	}
	refusal, err := s.givers.WhyNotGiver(ctx, caller)
	if err != nil {
		return nil, err
	}
	if refusal != "" {
		s.record(ctx, allowChangesAction, input.NodeID, core.Refused)
		return nil, huma.Error403Forbidden(refusal)
	}
	if !s.isLinked(input.NodeID) {
		return nil, core.NodeError(nodelink.ErrDisconnected)
	}
	if err := s.queries.AllowGitHubChanges(ctx, store.AllowGitHubChangesParams{NodeID: input.NodeID, AllowedAt: s.now()}); err != nil {
		return nil, fmt.Errorf("allow changes on GitHub: %w", err)
	}
	s.record(ctx, allowChangesAction, input.NodeID, core.Succeeded)
	return &core.Empty{}, nil
}

func (s *Service) mergePullRequest(ctx context.Context, input *MergePullRequestInput) (*core.Output[AgentPullRequestDone], error) {
	asked := input.Body
	projectID, err := projectIDFrom(input.ProjectID)
	if err != nil {
		return nil, err
	}
	release, err := s.holdPull(ctx, projectID, input.Number)
	if err != nil {
		return nil, err
	}
	defer release()
	done, err := s.changeOnGitHub(ctx, mergeAction, &input.PullRequestPathInput, asked.PullRequestPlace, nodelink.MethodAgentMergePullRequest, func(at nodelink.AgentPullRequestAsk) any {
		return nodelink.AgentMergeAsk{AgentPullRequestAsk: at, Head: asked.Head, Method: asked.Method}
	})
	if err != nil || done.Body.Hindrance != "" {
		return done, err
	}
	if err := s.queries.EndAgentPullMerge(context.WithoutCancel(ctx), store.EndAgentPullMergeParams{ProjectID: projectID, Number: input.Number}); err != nil {
		s.logger.Warn("a pull request that is merged is still looked after", "pullRequest", input.Number, "error", err)
	}
	return done, nil
}

func (s *Service) commentOnPullRequest(ctx context.Context, input *CommentOnPullRequestInput) (*core.Empty, error) {
	asked := input.Body
	done, err := s.changeOnGitHub(ctx, commentAction, &input.PullRequestPathInput, asked.PullRequestPlace, nodelink.MethodAgentCommentOnRequest, func(at nodelink.AgentPullRequestAsk) any {
		return nodelink.AgentCommentAsk{AgentPullRequestAsk: at, Body: asked.Text}
	})
	switch {
	case err != nil:
		return nil, err
	case done.Body.Hindrance != "":
		return nil, huma.Error409Conflict(fmt.Sprintf("GitHub refused the comment. %s", done.Body.Said))
	default:
		return &core.Empty{}, nil
	}
}

func (s *Service) pullToChange(ctx context.Context, action string, path *PullRequestPathInput, at PullRequestPlace) (target string, err error) {
	if _, err := callerOf(ctx); err != nil {
		return "", err
	}
	projectID, err := s.placeOfPull(ctx, path, at)
	if err != nil {
		return "", err
	}
	target = pullTarget(at.NodeID, projectID, path.Number)
	isAllowed, err := s.queries.MayChangeGitHub(ctx, at.NodeID)
	if err != nil {
		return "", fmt.Errorf("find out if a computer may write to GitHub: %w", err)
	}
	if !isAllowed {
		s.record(ctx, action, target, core.Refused)
		return "", huma.Error403Forbidden("nobody allowed changes on GitHub through this computer yet")
	}
	return target, nil
}

func (s *Service) placeOfPull(ctx context.Context, path *PullRequestPathInput, at PullRequestPlace) (projectID uuid.UUID, err error) {
	projectID, err = projectIDFrom(path.ProjectID)
	if err != nil {
		return uuid.UUID{}, err
	}
	places, err := s.placesOfProject(ctx, projectID)
	if err != nil {
		return uuid.UUID{}, err
	}
	if !slices.Contains(places, projectFolder{nodeID: at.NodeID, folder: at.Directory}) {
		return uuid.UUID{}, huma.Error404NotFound("the project is not in this folder of this computer")
	}
	return projectID, nil
}

func pullTarget(nodeID string, projectID uuid.UUID, number int64) string {
	return fmt.Sprintf("%s %s#%d", nodeID, projectID, number)
}

func (s *Service) changeOnGitHub(ctx context.Context, action string, path *PullRequestPathInput, at PullRequestPlace, method string, askAt func(at nodelink.AgentPullRequestAsk) any) (*core.Output[AgentPullRequestDone], error) {
	target, err := s.pullToChange(ctx, action, path, at)
	if err != nil {
		return nil, err
	}
	var done nodelink.AgentPullRequestDone
	err = s.call(ctx, gitHubChangeTimeout, at.NodeID, method, askAt(nodelink.AgentPullRequestAsk{Directory: at.Directory, Number: path.Number}), &done)
	switch {
	case err != nil:
		s.record(ctx, action, target, core.Failed)
		return nil, core.NodeError(err)
	case done.Obstacle != "":
		s.record(ctx, action, target, core.Failed)
		return nil, huma.Error502BadGateway("GitHub did not answer this computer, so it is not known whether it was done")
	case done.Hindrance != "":
		s.record(ctx, action, target, core.Refused)
	default:
		s.record(ctx, action, target, core.Succeeded)
	}
	return &core.Output[AgentPullRequestDone]{Body: AgentPullRequestDone{
		Hindrance: known(done.Hindrance, mergeHindrances, gitHubRefused), Said: shorten.To(done.Said, pullRequestTitleMax),
	}}, nil
}
