package agents

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	begunByManager = "manager"

	handleLength   = 6
	shortestHandle = 4
	crewBodyLimit  = 1 << 20
)

type crewRefusalError string

func (r crewRefusalError) Error() string {
	return string(r)
}

const (
	errNoTools       = crewRefusalError("You have no tools of a project now. The owner decides who manages a project and who works in it.")
	errOnlyManager   = crewRefusalError("Only the manager of the project may do this.")
	errOnlyWorker    = crewRefusalError("Only a worker of the project may do this.")
	errPlanFirst     = crewRefusalError("The owner has not approved your plan yet, so no worker can begin.")
	errUnknownTool   = crewRefusalError("The hub does not know this tool. It may run an older version of tsynapse.")
	errBadArguments  = crewRefusalError("The hub cannot read what you asked for.")
	errNoWorkerNamed = crewRefusalError("Name the worker, as list_workers gives it.")
	errNotLeading    = crewRefusalError("You no longer manage this project.")
)

type seat struct {
	session store.AgentSession
	project store.AgentProject
	role    string
}

type crewTool struct {
	role string
	use  func(s *Service, ctx context.Context, asking seat, arguments json.RawMessage) (string, error)
}

var crewTools = map[string]crewTool{
	nodelink.CrewListComputers:  {nodelink.CrewManager, asked((*Service).listCrewComputers)},
	nodelink.CrewListWorkers:    {nodelink.CrewManager, asked((*Service).listCrew)},
	nodelink.CrewStartWorker:    {nodelink.CrewManager, asked((*Service).startWorker)},
	nodelink.CrewMessageWorker:  {nodelink.CrewManager, asked((*Service).messageWorker)},
	nodelink.CrewReadWorker:     {nodelink.CrewManager, asked((*Service).readWorker)},
	nodelink.CrewWaitForWorkers: {nodelink.CrewManager, asked((*Service).waitForWorkers)},
	nodelink.CrewStopWorker:     {nodelink.CrewManager, asked((*Service).stopWorker)},
	nodelink.CrewMessageManager: {nodelink.CrewWorker, asked((*Service).messageManager)},
	nodelink.CrewNameWork:       {nodelink.CrewWorker, asked((*Service).nameWork)},
}

var openToAll = map[string]func(*Service, context.Context, seat, json.RawMessage) (string, error){
	nodelink.ShowPage:    asked((*Service).showPage),
	nodelink.ShowPicture: asked((*Service).showPicture),

	nodelink.LeaveForOwner:       asked((*Service).leaveForOwner),
	nodelink.ListLeftForOwner:    asked((*Service).listLeftForOwner),
	nodelink.ReplaceLeftForOwner: asked((*Service).replaceLeftForOwner),
}

func asked[Asked any](use func(s *Service, ctx context.Context, asking seat, wanted Asked) (string, error)) func(*Service, context.Context, seat, json.RawMessage) (string, error) {
	return func(s *Service, ctx context.Context, asking seat, arguments json.RawMessage) (string, error) {
		var wanted Asked
		if len(arguments) > 0 && json.Unmarshal(arguments, &wanted) != nil {
			return "", errBadArguments
		}
		return use(s, ctx, asking, wanted)
	}
}

func (n *nodeHandlers) crew(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var ask nodelink.AgentCrewAsk
	if len(body) > crewBodyLimit || json.Unmarshal(body, &ask) != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the request of the agent is not valid")
	}
	answer, err := n.service.useTool(ctx, n.nodeID, ask)
	if err == nil {
		return answer, nil
	}
	if reason, isKnown := whyCrewFailed(err); isKnown {
		return nodelink.AgentCrewAnswer{Text: reason, Failed: true}, nil
	}
	return nil, fmt.Errorf("use %s for session %s: %w", shorten.Line(ask.Tool, toolLimit), shorten.Line(ask.SessionID, toolLimit), err)
}

func (s *Service) useTool(ctx context.Context, nodeID string, ask nodelink.AgentCrewAsk) (nodelink.AgentCrewAnswer, error) {
	asking, err := s.seatOf(ctx, nodeID, ask)
	if err != nil {
		return nodelink.AgentCrewAnswer{}, err
	}
	if show, isKnown := openToAll[ask.Tool]; isKnown {
		text, err := show(s, ctx, asking, ask.Arguments)
		return nodelink.AgentCrewAnswer{Text: text}, err
	}
	if nodelink.IsPhoneTool(ask.Tool) {
		return s.usePhone(ctx, asking.session, ask)
	}
	if ask.Tool == nodelink.DeviceNotifications {
		return s.readNotifications(ctx, asking.session, ask)
	}
	if nodelink.IsDeviceTool(ask.Tool) {
		return s.useDevice(ctx, asking.session, ask)
	}
	text, err := s.useCrewTool(ctx, asking, ask)
	return nodelink.AgentCrewAnswer{Text: text}, err
}

func (s *Service) useCrewTool(ctx context.Context, asking seat, ask nodelink.AgentCrewAsk) (string, error) {
	tool, isKnown := crewTools[ask.Tool]
	switch {
	case !isKnown:
		return "", errUnknownTool
	case asking.role == nodelink.CrewNone:
		return "", errNoTools
	case asking.role != tool.role && tool.role == nodelink.CrewManager:
		return "", errOnlyManager
	case asking.role != tool.role:
		return "", errOnlyWorker
	}
	return tool.use(s, ctx, asking, ask.Arguments)
}

func (s *Service) seatOf(ctx context.Context, nodeID string, ask nodelink.AgentCrewAsk) (seat, error) {
	session, err := s.findNamed(ctx, ask.SessionID)
	if errors.Is(err, errUnknownSession) || err == nil && (session.NodeID != nodeID || session.Run != ask.Run || !isActive(session.State)) {
		return seat{}, errNoTools
	}
	if err != nil {
		return seat{}, err
	}
	return s.seatFor(ctx, session)
}

func (s *Service) seatFor(ctx context.Context, session store.AgentSession) (seat, error) {
	taken := seat{session: session, role: nodelink.CrewNone}
	if session.ProjectID == nil {
		return taken, nil
	}
	project, err := s.queries.GetAgentProject(ctx, *session.ProjectID)
	if errors.Is(err, pgx.ErrNoRows) {
		return taken, nil
	}
	if err != nil {
		return taken, fmt.Errorf("read the project of an agent: %w", err)
	}
	taken.project = project
	taken.role = crewRole(session, project.Kind, project.ManagerID != nil, project.ManagerID != nil && *project.ManagerID == session.ID)
	return taken, nil
}

func crewRole(session store.AgentSession, projectKind string, isLed, leads bool) string {
	switch {
	case session.ApprovalPolicy == readOnlyPolicy || projectKind == projectOfSession:
		return nodelink.CrewNone
	case leads:
		return nodelink.CrewManager
	case session.IsWorker && isLed:
		return nodelink.CrewWorker
	default:
		return nodelink.CrewNone
	}
}

func whyCrewFailed(err error) (reason string, isKnown bool) {
	var refused crewRefusalError
	var toldRefusal core.AgentRefusalError
	switch {
	case errors.As(err, &refused):
		return refused.Error(), true
	case errors.As(err, &toldRefusal):
		return toldRefusal.Error(), true
	case errors.Is(err, errFolderTaken):
		return "Another agent works in this folder, and it has no Git repository, so only one can change files in it at a time.", true
	case isRefused(err), isAway(err), mayWorkLater(err), errors.As(err, new(*nodelink.Error)):
		return sentence(explain(err)), true
	default:
		return "", false
	}
}

func handleOf(session store.AgentSession) string {
	written := session.ID.String()
	return written[len(written)-handleLength:]
}

func (s *Service) workersOf(ctx context.Context, project store.AgentProject) ([]store.AgentSession, error) {
	workers, err := s.queries.ListAgentWorkers(ctx, project.ID)
	if err != nil {
		return nil, fmt.Errorf("list the workers of a project: %w", err)
	}
	return workers, nil
}

func (s *Service) workerNamed(ctx context.Context, asking seat, name string) (store.AgentSession, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return store.AgentSession{}, errNoWorkerNamed
	}
	workers, err := s.workersOf(ctx, asking.project)
	if err != nil {
		return store.AgentSession{}, err
	}
	for _, fits := range []func(worker store.AgentSession) bool{
		func(worker store.AgentSession) bool {
			return len(name) >= shortestHandle && strings.HasSuffix(worker.ID.String(), name)
		},
		func(worker store.AgentSession) bool { return strings.ToLower(worker.Title) == name },
	} {
		found := slices.DeleteFunc(slices.Clone(workers), func(worker store.AgentSession) bool { return !fits(worker) })
		switch len(found) {
		case 0:
			continue
		case 1:
			return found[0], nil
		default:
			return store.AgentSession{}, crewRefusalError("Several workers are called that. Use the id that list_workers gives.")
		}
	}
	return store.AgentSession{}, crewRefusalError("This project has no such worker. Look at list_workers.")
}

func mostOf(manager store.AgentSession) string {
	return narrower(manager.ApprovalPolicy, manager.RunningPolicy)
}

func projectName(project store.AgentProject) string {
	return cmp.Or(project.Title, project.Name)
}

func newNoteID() (uuid.UUID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("name a note between agents: %w", err)
	}
	return id, nil
}
