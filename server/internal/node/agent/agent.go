package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/heavy"
	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/node/skills"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	sessionLimit     = 20
	defaultIdleLimit = 30 * time.Minute
	defaultHaltLimit = 20 * time.Second
)

var (
	errNoAgent = errors.New("no coding agent is installed")
)

var modelPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/@\[\]-]*$`)

type Executor struct {
	logger         *slog.Logger
	instance       string
	stateDirectory string
	state          *os.Root
	providers      []provider
	locate         func(ctx context.Context, name string) (string, error)
	timing         timing
	hub            *hubLink
	live           *liveBoards
	settings       config.Node
	fetch          fetcher
	upload         uploader
	pageShelves    func() []string
	attachments    *attachments
	tracker        *tracker
	worktrees      *worktrees
	gits           *answers[string]
	beginPatience  time.Duration
	turnLimits     turnLimits
	locateGit      func(ctx context.Context) (string, error)
	gitHubs        *answers[string]
	locateGitHub   func(ctx context.Context) (string, error)
	versions       versions
	logins         *answers[string]
	models         *answers[offered]
	offered        *answers[[]nodelink.AgentCommand]
	listed         *fileLists
	limits         *limitBoard
	accounts       *accountBoard
	repositories   *answers[nodelink.AgentFolders]
	chosen         map[string]string
	skillPlaces    func() (skills.Places, error)
	skillShelf     *skills.Shelf
	skillSearch    *answers[skills.Found]
	skillAbility   *answers[bool]
	meter          *processes.Meter
	limit          *limitKeeper
	queue          *heavy.Queue
	queueProgram   string
	news           chan struct{}
	answering      sync.Mutex

	mutex    sync.Mutex
	wanted   []string
	roots    []string
	missing  []string
	closed   bool
	sessions map[string]*session
	boxes    map[string]*outbox
	begun    []nodelink.AgentRun
}

func New(settings config.Node, logger *slog.Logger) *Executor {
	executor := &Executor{
		wanted:       settings.AgentRoots,
		settings:     settings,
		logger:       logger,
		instance:     uuid.NewString(),
		providers:    providers(),
		timing:       timing{answer: defaultAnswerTimeout, idle: defaultIdleLimit, work: defaultWorkLimit, halt: defaultHaltLimit, hook: defaultHookPatience},
		hub:          newHubLink(),
		live:         newLiveBoards(),
		versions:     newVersions(),
		logins:       newLogins(),
		models:       newModels(),
		offered:      newCommands(),
		limits:       newLimitBoard(),
		accounts:     newAccountBoard(),
		repositories: newRepositories(),
		gits:         newGitFinder(),
		gitHubs:      newGitFinder(),
		skillPlaces:  skills.UsualPlaces,
		pageShelves:  skillPages,
		skillSearch:  newSkillSearch(),
		skillAbility: newSkillAbility(),
		meter:        &processes.Meter{},
		limit:        newLimitKeeper(settings.LimitAgents, logger),

		beginPatience: beginPatience,
		turnLimits:    usualTurnLimits,

		chosen:   map[string]string{claudeName: settings.ClaudePath, codexName: settings.CodexPath},
		news:     make(chan struct{}, 1),
		sessions: map[string]*session{},
		boxes:    map[string]*outbox{},
	}
	executor.locate, executor.locateGit, executor.locateGitHub = executor.findProgram, executor.findGit, executor.findGitHub
	executor.listed = newFileLists(executor.listFiles)
	executor.limit.pause = executor.pauseSessions
	if settings.LimitAgents {
		executor.offerQueue(settings.StateDir)
	}
	return executor
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityAgent
}

func (e *Executor) Available(ctx context.Context) error {
	if err := e.lacks(ctx); err != nil {
		return err
	}
	return e.recover()
}

func (e *Executor) Check(ctx context.Context) error {
	if e.isBusy() {
		return nil
	}
	return e.lacks(ctx)
}

func (e *Executor) lacks(ctx context.Context) error {
	if _, err := e.openFolders(); err != nil {
		return err
	}
	var failures []error
	for _, provider := range e.providers {
		_, err := e.locate(ctx, provider.name())
		if err == nil {
			return nil
		}
		if !errors.Is(err, errNotInstalled) {
			failures = append(failures, err)
		}
	}
	if len(failures) > 0 {
		return errors.Join(failures...)
	}
	return errNoAgent
}

func (e *Executor) Busy() string {
	if e.limit.isPaused() {
		return ""
	}
	for _, running := range e.running() {
		if running.isBusy() {
			return "an agent works, waits for an answer or still runs something in the background"
		}
	}
	return ""
}

func (e *Executor) Holds() string {
	if len(e.running()) > 0 {
		return "an agent is open"
	}
	return ""
}

func (e *Executor) isBusy() bool {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	return len(e.sessions)+len(e.boxes) > 0
}

func (e *Executor) recover() error {
	if e.stateDirectory == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return fmt.Errorf("find the settings folder: %w", err)
		}
		e.stateDirectory = filepath.Join(base, "tsynapse", "agents")
	}
	if err := os.MkdirAll(e.stateDirectory, 0o700); err != nil {
		return fmt.Errorf("create the folder for agent events: %w", err)
	}
	state, err := os.OpenRoot(e.stateDirectory)
	if err != nil {
		return fmt.Errorf("open the folder for agent events: %w", err)
	}
	if err := e.openHub(); err != nil {
		return errors.Join(err, state.Close())
	}
	kept, err := openAttachments(state, e.stateDirectory, e.fetch, e.logger)
	if err != nil {
		return errors.Join(err, state.Close())
	}
	followed, err := openTracker(state, e.stateDirectory, e.git, e.beginPatience, e.turnLimits, e.logger)
	if err != nil {
		return errors.Join(err, state.Close())
	}
	trees, err := openWorktrees(state, e.stateDirectory, e.logger)
	if err != nil {
		return errors.Join(err, state.Close())
	}
	shelf, err := skills.OpenShelf(state, e.stateDirectory)
	if err != nil {
		e.logger.Warn("the folder for the links to skills cannot be used", "error", withoutPath(err))
	}
	boxes, err := e.openLeft(state)
	if err != nil {
		for _, box := range boxes {
			box.close()
		}
		return errors.Join(err, state.Close())
	}
	e.state, e.boxes, e.attachments, e.tracker, e.worktrees = state, boxes, kept, followed, trees
	e.skillShelf = shelf
	e.limit.open(state)
	go e.limit.keep(e.isBusy)
	return nil
}

func (e *Executor) openHub() error {
	if e.fetch != nil && e.upload != nil {
		return nil
	}
	requests, err := node.NewHubRequests(e.settings)
	if err != nil {
		return err
	}
	if e.fetch == nil {
		e.fetch = requests.AgentAttachment
	}
	if e.upload == nil {
		e.upload = requests.AddAgentAttachment
	}
	return nil
}

func (e *Executor) openLeft(state *os.Root) (map[string]*outbox, error) {
	boxes := map[string]*outbox{}
	left, err := leftSessions(state)
	if err != nil {
		return boxes, err
	}
	for _, sessionID := range left {
		remembered := roster{folder: state, sessionID: sessionID, logger: e.logger}
		processes.KillLeftovers(sessionID, remembered.load())
		remembered.save(nil)
		box, err := openOutbox(state, sessionID, e.tell, e.logger)
		if err != nil {
			return boxes, err
		}
		if box.isEmpty() {
			box.remove()
			continue
		}
		boxes[sessionID] = box
	}
	return boxes, nil
}

func (e *Executor) tell() {
	select {
	case e.news <- struct{}{}:
	default:
	}
}

func (e *Executor) Handlers(node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodAgentList:      e.list,
		nodelink.MethodAgentFolders:   e.folders,
		nodelink.MethodAgentPlaces:    e.places,
		nodelink.MethodAgentStart:     e.start,
		nodelink.MethodAgentSend:      e.send,
		nodelink.MethodAgentStop:      e.stop,
		nodelink.MethodAgentWatch:     e.watch,
		nodelink.MethodAgentInterrupt: e.interrupt,
		nodelink.MethodAgentAdjust:    e.adjust,
		nodelink.MethodAgentCommands:  e.commands,
		nodelink.MethodAgentFiles:     e.files,
		nodelink.MethodAgentAccounts:  e.listAccounts,
		nodelink.MethodAgentSkills:    e.skills,
		nodelink.MethodAgentLoad:      e.load,
		nodelink.MethodAgentLimit:     e.setLimit,
		nodelink.MethodAgentCrewRole:  e.changeCrewRole,
		nodelink.MethodAgentPage:      e.page,

		nodelink.MethodAgentStartAttached: e.start,
		nodelink.MethodAgentSendAttached:  e.send,
		nodelink.MethodAgentSendNext:      e.sendNext,
		nodelink.MethodAgentStartPlanned:  e.start,
		nodelink.MethodAgentForget:        e.forget,

		nodelink.MethodAgentChanges: e.changes,
		nodelink.MethodAgentDiff:    e.diff,
		nodelink.MethodAgentGone:    e.gone,

		nodelink.MethodAgentTurns:       e.turns,
		nodelink.MethodAgentTurnChanges: e.turnChanges,
		nodelink.MethodAgentTurnDiff:    e.turnDiff,

		nodelink.MethodAgentBranches:       e.branches,
		nodelink.MethodAgentStartWorktree:  e.start,
		nodelink.MethodAgentRemoveWorktree: e.removeWorktree,
	}
}

func (e *Executor) list(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
	_, _ = e.openFolders()
	found := make([]*nodelink.AgentProvider, len(e.providers))
	var group sync.WaitGroup
	for index, provider := range e.providers {
		group.Go(func() {
			program, err := e.locate(ctx, provider.name())
			if errors.Is(err, errNotInstalled) {
				return
			}
			if err != nil {
				found[index] = &nodelink.AgentProvider{Name: provider.name(), Problem: err.Error()}
				return
			}
			version, err := e.versions.of(ctx, program)
			if err != nil {
				e.logger.Warn("an agent is left out", "provider", provider.name(), "reason", err)
				return
			}
			answer := &nodelink.AgentProvider{
				Name: provider.name(), Version: version, Plans: true, Limits: e.limits.of(provider.name()),
			}
			var details sync.WaitGroup
			details.Go(func() { answer.Problem = e.loginProblem(ctx, provider, program, version) })
			details.Go(func() {
				known, _ := e.modelsOf(ctx, provider, program, version)
				answer.Models, answer.Efforts, answer.Offers = known.models, known.efforts, known.offers()
			})
			details.Wait()
			found[index] = answer
		})
	}
	group.Wait()
	answer := nodelink.AgentProviders{Providers: []nodelink.AgentProvider{}, Roots: e.allowed(), Missing: e.absent()}
	for _, provider := range found {
		if provider != nil {
			answer.Providers = append(answer.Providers, *provider)
		}
	}
	return answer, nil
}

func (e *Executor) start(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentStart
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the start request is not valid")
	}
	if err := checkStart(request); err != nil {
		return nil, err
	}
	provider, program, err := e.providerFor(ctx, request.Provider)
	if err != nil {
		return nil, err
	}
	if err := e.checkMemory(ctx, provider, program, request.ResumeToken); err != nil {
		return nil, err
	}
	directory, worktree, err := e.workplace(ctx, request)
	if err != nil {
		return nil, err
	}
	attached, err := e.attachments.collect(ctx, request.SessionID, request.Attachments)
	if err != nil {
		return nil, err
	}
	e.tracker.begin(ctx, request.SessionID, directory)
	opened, err := e.reserve(ctx, request, directory)
	if err != nil {
		return nil, err
	}
	if opened != nil {
		opened.attachments, opened.limits, opened.limit = e.attachments, e.limits, e.limit
		e.limit.tell(opened)
		opened.skills = e.giveSkills(ctx, provider, request.SkillsOff)
		opened.withoutAuto = e.withoutAuto(ctx, provider, program, request.ApprovalPolicy)
		if err := opened.open(provider, program, request, directory, attached); err != nil {
			e.logger.Error("start an agent", "session", request.SessionID, "provider", request.Provider, "error", err)
			e.release(opened)
			return nil, nodelink.Errorf(nodelink.CodeInternal, "the agent did not start")
		}
		e.logger.Info("an agent started", "session", request.SessionID, "run", request.Run, "provider", request.Provider)
		go func() {
			<-opened.done
			e.release(opened)
		}()
	}
	return nodelink.AgentStarted{Instance: e.instance, Worktree: worktree}, nil
}

func (e *Executor) providerFor(ctx context.Context, name string) (provider, string, error) {
	index := slices.IndexFunc(e.providers, func(provider provider) bool { return provider.name() == name })
	if index < 0 {
		return nil, "", nodelink.Errorf(nodelink.CodeInvalid, "the agent %q is not known", name)
	}
	program, err := e.locate(ctx, name)
	if errors.Is(err, errNotInstalled) {
		return nil, "", nodelink.Errorf(nodelink.CodeNotFound, "%s is not installed on this computer", name)
	}
	if err != nil {
		return nil, "", nodelink.Errorf(nodelink.CodeNotFound, "%s", err)
	}
	return e.providers[index], program, nil
}

func (e *Executor) openDirectory(wanted string) (string, error) {
	_, _ = e.openFolders()
	return allowedDirectory(e.allowed(), wanted)
}

func checkStart(request nodelink.AgentStart) error {
	switch {
	case uuid.Validate(request.SessionID) != nil || request.Run < 1 || request.LastEvent < 0:
		return nodelink.Errorf(nodelink.CodeInvalid, "the session is not valid")
	case strings.TrimSpace(request.Prompt) == "" && len(request.Attachments) == 0:
		return nodelink.Errorf(nodelink.CodeInvalid, "the prompt is blank")
	case len(request.SkillsOff) > nodelink.MostSkillsTurnedOff:
		return errBadSkillChoice
	case request.Fork != nil && (request.ResumeToken != "" || !isForkable(*request.Fork)):
		return errBadFork
	case request.Plans && request.ApprovalPolicy == policyReadOnly:
		return nodelink.Errorf(nodelink.CodeInvalid, "a session that may only read has no plan to approve")
	}
	return choices{model: request.Model, effort: request.Effort, policy: request.ApprovalPolicy}.check()
}

func (e *Executor) release(ended *session) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	if e.sessions[ended.id] == ended {
		delete(e.sessions, ended.id)
	}
	e.discard(ended.id)
}

func (e *Executor) discard(sessionID string) {
	box := e.boxes[sessionID]
	if box != nil && e.sessions[sessionID] == nil && !e.closed && box.isEmpty() {
		delete(e.boxes, sessionID)
		box.remove()
	}
}

func (e *Executor) find(sessionID string) *session {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	return e.sessions[sessionID]
}

func (e *Executor) send(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	request, err := readMessage(body)
	if err != nil {
		return nil, err
	}
	running := e.find(request.SessionID)
	if running == nil || running.run != request.Run {
		return nil, errNotRunning
	}
	return nil, running.take(ctx, request, false)
}

func (e *Executor) forget(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentForget
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the session is not valid")
	}
	if e.find(request.SessionID) != nil {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the agent still runs")
	}
	return nil, e.attachments.forget(request.SessionID, time.Now())
}

func (e *Executor) stop(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentStop
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the stop request is not valid")
	}
	running := e.find(request.SessionID)
	if running == nil || running.run > request.Run {
		return nil, nil
	}
	go running.end(stateStopped, "")
	select {
	case <-running.done:
		return nil, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (e *Executor) running() []*session {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	return slices.Collect(maps.Values(e.sessions))
}
