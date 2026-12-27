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
)

const (
	changesTimeout = 18 * time.Second

	changedFilesMax = 1000
	nestedMax       = 50
	changedPathMax  = 4096
	fileDiffMax     = 1 << 20
	privateAnswer   = "no-store"
)

var (
	obstacles = []string{
		nodelink.ObstacleNoGit, nodelink.ObstacleNoRepository, nodelink.ObstacleIgnored, nodelink.ObstacleSlow,
		nodelink.ObstacleNotBegun, nodelink.ObstacleNoFolder, nodelink.ObstacleUnreadable,
	}
	hiddenReasons = []string{nodelink.HiddenBinary, nodelink.HiddenLarge}

	errCannotCompare = core.Problem(http.StatusConflict, olderNode, "This computer runs an older version of tsyn, which cannot show what changed. Update it.")
)

type AgentFolderChanges struct {
	Obstacle string             `json:"obstacle,omitempty" enum:"no_git,no_repository,ignored,slow,not_begun,no_folder,unreadable" doc:"Why the changes cannot be shown"`
	Since    *time.Time         `json:"since,omitempty" doc:"When the session began to follow its folder"`
	Files    []AgentChangedFile `json:"files" nullable:"false"`
	Unlisted int64              `json:"unlisted" doc:"How many changed files are not in the list"`
	Added    int64              `json:"added" doc:"Lines in all files, also in those that are not in the list"`
	Removed  int64              `json:"removed"`
	Nested   []string           `json:"nested" nullable:"false" doc:"Folders with a Git repository of their own, which are left out"`
	LeftOut  int64              `json:"leftOut,omitempty" doc:"How many files are missing in all of this because only commits from elsewhere changed them, for example when the agent took over the main branch"`
}

type AgentChangedFile struct {
	Kind    string `json:"kind" enum:"create,change,delete,move"`
	Path    string `json:"path" doc:"Relative to the folder of the session"`
	From    string `json:"from,omitempty" doc:"The path before the file was moved"`
	Added   int64  `json:"added"`
	Removed int64  `json:"removed"`
	Hidden  string `json:"hidden,omitempty" enum:"binary,large" doc:"Why the file has no diff"`
	Version string `json:"version" doc:"Differs when the file changed again"`
}

type ChangesInput struct {
	PathInput
	SpanInput
}

type ChangedFileInput struct {
	PathInput
	SpanInput
	Path string `query:"path" required:"true" minLength:"1" maxLength:"4096" doc:"The file, as in the list of changes"`
	From string `query:"from" maxLength:"4096" doc:"The path before the file was moved, as in the list of changes"`
}

type PrivateOutput[T any] struct {
	CacheControl string `header:"Cache-Control"`
	Body         T
}

func (s *Service) registerChanges(api huma.API) {
	huma.Register(api, core.Operation("list-agent-changes", http.MethodGet, "/agent-sessions/{sessionId}/changes", tag, "List the files that are different since an agent session began", http.StatusOK), s.listChanges)
	huma.Register(api, core.Operation("list-agent-turns", http.MethodGet, "/agent-sessions/{sessionId}/turns", tag, "List the turns of an agent session whose changes can be shown", http.StatusOK), s.listTurns)
	huma.Register(api, core.Operation("get-agent-change", http.MethodGet, "/agent-sessions/{sessionId}/changes/file", tag, "Compare one file with the beginning of an agent session", http.StatusOK), s.getChange)
}

func (s *Service) listChanges(ctx context.Context, input *ChangesInput) (*PrivateOutput[AgentFolderChanges], error) {
	var found nodelink.AgentChanges
	err := s.askAboutChanges(ctx, &input.PathInput, func(sessionID string) (string, any) {
		if span := input.span(); span != (nodelink.AgentSpan{}) {
			return nodelink.MethodAgentTurnChanges, nodelink.AgentTurnChangesAsk{SessionID: sessionID, AgentSpan: span}
		}
		return nodelink.MethodAgentChanges, nodelink.AgentChangesAsk{SessionID: sessionID}
	}, &found)
	if err != nil {
		return nil, err
	}
	return &PrivateOutput[AgentFolderChanges]{CacheControl: privateAnswer, Body: toFolderChanges(found)}, nil
}

func (s *Service) getChange(ctx context.Context, input *ChangedFileInput) (*PrivateOutput[AgentChange], error) {
	var found nodelink.AgentChange
	err := s.askAboutChanges(ctx, &input.PathInput, func(sessionID string) (string, any) {
		asked := nodelink.AgentDiff{SessionID: sessionID, Path: input.Path, From: input.From}
		if span := input.span(); span != (nodelink.AgentSpan{}) {
			return nodelink.MethodAgentTurnDiff, nodelink.AgentTurnDiff{AgentDiff: asked, AgentSpan: span}
		}
		return nodelink.MethodAgentDiff, asked
	}, &found)
	if err != nil {
		return nil, err
	}
	change := toChange(found, fileDiffMax)
	change.Path, change.From = input.Path, input.From
	return &PrivateOutput[AgentChange]{CacheControl: privateAnswer, Body: change}, nil
}

func (s *Service) askAboutChanges(ctx context.Context, input *PathInput, ask func(sessionID string) (method string, parameters any), answer any) error {
	if _, err := callerOf(ctx); err != nil {
		return err
	}
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return err
	}
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return problem(err)
	}
	method, parameters := ask(sessionID.String())
	err = s.call(ctx, changesTimeout, session.NodeID, method, parameters, answer)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return cannotCompare(method)
	}
	return core.NodeError(err)
}

func toFolderChanges(found nodelink.AgentChanges) AgentFolderChanges {
	changes := AgentFolderChanges{
		Obstacle: known(found.Obstacle, obstacles, nodelink.ObstacleUnreadable),
		Files:    []AgentChangedFile{},
		Unlisted: max(found.Unlisted, 0),
		Added:    max(found.Added, 0),
		Removed:  max(found.Removed, 0),
		Nested:   append([]string{}, found.Nested[:min(len(found.Nested), nestedMax)]...),
		LeftOut:  max(found.LeftOut, 0),
	}
	if !found.Since.IsZero() {
		changes.Since = &found.Since
	}
	for _, file := range found.Files {
		if len(changes.Files) >= changedFilesMax || len(file.Path) > changedPathMax || len(file.From) > changedPathMax {
			changes.Unlisted++
			continue
		}
		changes.Files = append(changes.Files, AgentChangedFile{
			Kind:    changeKind(file.Kind),
			Path:    file.Path,
			From:    file.From,
			Added:   max(file.Added, 0),
			Removed: max(file.Removed, 0),
			Hidden:  known(file.Hidden, hiddenReasons, nodelink.HiddenBinary),
			Version: file.Version,
		})
	}
	return changes
}

func (s *Service) goneSessions(ctx context.Context, nodeID string, tracked []string) ([]string, error) {
	var asked []uuid.UUID
	for _, text := range tracked[:min(len(tracked), reportedFoldersMax)] {
		if sessionID, err := uuid.Parse(text); err == nil {
			asked = append(asked, sessionID)
		}
	}
	if len(asked) == 0 {
		return nil, nil
	}
	existing, err := s.queries.ListExistingAgentSessions(ctx, store.ListExistingAgentSessionsParams{NodeID: nodeID, SessionIds: asked})
	if err != nil {
		return nil, fmt.Errorf("list the agent sessions of a node: %w", err)
	}
	var gone []string
	for _, sessionID := range asked {
		if !slices.Contains(existing, sessionID) {
			gone = append(gone, sessionID.String())
		}
	}
	return gone, nil
}

func (s *Service) forgetBeginning(ctx context.Context, session store.AgentSession) {
	if !s.isLinked(session.NodeID) {
		return
	}
	err := s.call(ctx, forgetTimeout, session.NodeID, nodelink.MethodAgentGone, nodelink.AgentGone{SessionID: session.ID.String()}, nil)
	if err != nil && !nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		s.logger.Warn("a node keeps the beginning of a session until it connects again", "session", session.ID, "node", session.NodeID, "error", err)
	}
}
