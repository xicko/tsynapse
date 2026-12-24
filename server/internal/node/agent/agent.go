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
	attachments    *attachments
	tracker        *tracker
	worktrees      *worktrees
	gits           *answers[string]
	beginPatience  time.Duration
	locateGit      func(ctx context.Context) (string, error)
	versions       versions
	logins         *answers[string]
	models         *answers[offered]
	offered        *answers[[]nodelink.AgentCommand]
	listed         *fileLists
	limits         *limitBoard
	repositories   *answers[nodelink.AgentFolders]
	chosen         map[string]string
	news           chan struct{}

	mutex    sync.Mutex
	wanted   []string
	roots    []string
	missing  []string
	closed   bool
	sessions map[string]*session
	boxes    map[string]*outbox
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
		repositories: newRepositories(),
		gits:         newGitFinder(),

		beginPatience: beginPatience,

		chosen:   map[string]string{claudeName: settings.ClaudePath, codexName: settings.CodexPath},
		news:     make(chan struct{}, 1),
		sessions: map[string]*session{},
		boxes:    map[string]*outbox{},
	}
	executor.locate, executor.locateGit = executor.findProgram, executor.findGit
	executor.listed = newFileLists(executor.listFiles)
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
	kept, err := e.openAttachments(state)
	if err != nil {
		return errors.Join(err, state.Close())
	}
	followed, err := openTracker(state, e.stateDirectory, e.git, e.beginPatience, e.logger)
	if err != nil {
		return errors.Join(err, state.Close())
	}
	trees, err := openWorktrees(state, e.stateDirectory, e.logger)
	if err != nil {
		return errors.Join(err, state.Close())
	}
	boxes, err := e.openLeft(state)
	if err != nil {
		for _, box := range boxes {
			box.close()
		}
		return errors.Join(err, state.Close())
	}
	e.state, e.boxes, e.attachments, e.tracker, e.worktrees = state, boxes, kept, followed, trees
	return nil
}

func (e *Executor) openAttachments(state *os.Root) (*attachments, error) {
	fetch := e.fetch
	if fetch == nil {
		requests, err := node.NewHubRequests(e.settings)
		if err != nil {
			return nil, err
		}
		fetch = requests.AgentAttachment
	}
	return openAttachments(state, e.stateDirectory, fetch, e.logger)
}

func (e *Executor) openLeft(state *os.Root) (map[string]*outbox, error) {
	boxes := map[string]*outbox{}
	left, err := leftSessions(state)
	if err != nil {
		return boxes, err
	}
	for _, sessionID := range left {
		processes := roster{folder: state, sessionID: sessionID, logger: e.logger}
		killLeftovers(sessionID, processes.load())
		processes.save(nil)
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
		nodelink.MethodAgentStart:     e.start,
		nodelink.MethodAgentSend:      e.send,
		nodelink.MethodAgentStop:      e.stop,
		nodelink.MethodAgentWatch:     e.watch,
		nodelink.MethodAgentInterrupt: e.interrupt,
		nodelink.MethodAgentAdjust:    e.adjust,
		nodelink.MethodAgentCommands:  e.commands,
		nodelink.MethodAgentFiles:     e.files,

		nodelink.MethodAgentStartAttached: e.start,
		nodelink.MethodAgentSendAttached:  e.send,
		nodelink.MethodAgentStartPlanned:  e.start,
		nodelink.MethodAgentForget:        e.forget,

		nodelink.MethodAgentChanges: e.changes,
		nodelink.MethodAgentDiff:    e.diff,
		nodelink.MethodAgentGone:    e.gone,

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
			answer := &nodelink.AgentProvider{Name: provider.name(), Version: version, Plans: true}
			var details sync.WaitGroup
			details.Go(func() { answer.Problem = e.loginProblem(ctx, provider, program, version) })
			details.Go(func() {
				known := e.modelsOf(ctx, provider, program, version)
				answer.Models, answer.Efforts = known.models, known.efforts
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
		opened.attachments, opened.limits = e.attachments, e.limits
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
	case request.Model != "" && !modelPattern.MatchString(request.Model):
		return nodelink.Errorf(nodelink.CodeInvalid, "the model name is not valid")
	case !slices.Contains([]string{policyAsk, policyReadOnly, policyEdit}, request.ApprovalPolicy):
		return nodelink.Errorf(nodelink.CodeInvalid, "the approval policy is not known")
	case request.Plans && request.ApprovalPolicy == policyReadOnly:
		return nodelink.Errorf(nodelink.CodeInvalid, "a session that may only read has no plan to approve")
	}
	return choices{model: request.Model, effort: request.Effort, policy: request.ApprovalPolicy}.check()
}

func (e *Executor) reserve(ctx context.Context, request nodelink.AgentStart, directory string) (*session, error) {
	for {
		e.mutex.Lock()
		existing := e.sessions[request.SessionID]
		if existing == nil {
			opened, err := e.register(request, directory)
			e.mutex.Unlock()
			return opened, err
		}
		e.mutex.Unlock()
		if existing.run == request.Run {
			return nil, nil
		}
		if existing.run > request.Run {
			return nil, nodelink.Errorf(nodelink.CodeForbidden, "a later run of this session already started")
		}
		go existing.end(stateStopped, "")
		select {
		case <-existing.done:
			e.release(existing)
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (e *Executor) register(request nodelink.AgentStart, directory string) (*session, error) {
	if e.closed {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the node is shutting down")
	}
	if !isAllowed(e.roots, directory) {
		return nil, nodelink.Errorf(nodelink.CodeForbidden, folderReason)
	}
	if len(e.sessions) >= sessionLimit {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "%d agents already run on this computer, stop one first", sessionLimit)
	}
	box := e.boxes[request.SessionID]
	if box == nil {
		opened, err := openOutbox(e.state, request.SessionID, e.tell, e.logger)
		if err != nil {
			return nil, err
		}
		box = opened
		e.boxes[request.SessionID] = box
	}
	box.startAfter(request.LastEvent)
	opened := newSession(request.SessionID, request.Run, box, e.hub, e.timing.with(request.AnswerSeconds), e.logger)
	opened.directory = directory
	opened.answerSeconds = request.AnswerSeconds
	board, leave := e.live.join(request.SessionID)
	opened.live = board
	go func() {
		<-opened.done
		leave()
	}()
	e.sessions[request.SessionID] = opened
	return opened, nil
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
	var request nodelink.AgentSend
	if err := json.Unmarshal(body, &request); err != nil || (strings.TrimSpace(request.Text) == "" && len(request.Attachments) == 0) {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the message is not valid")
	}
	running := e.find(request.SessionID)
	if running == nil || running.run != request.Run {
		return nil, nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
	}
	return nil, running.take(ctx, request)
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

func (e *Executor) shutDown(running []*session, reason string) {
	var group sync.WaitGroup
	for _, session := range running {
		group.Go(func() {
			session.shutDown(reason)
			<-session.done
		})
	}
	group.Wait()
}

func (e *Executor) Close() {
	e.mutex.Lock()
	e.closed = true
	e.mutex.Unlock()
	e.shutDown(e.running(), shutdownReason)
	e.mutex.Lock()
	defer e.mutex.Unlock()
	for _, box := range e.boxes {
		box.close()
	}
	if e.state != nil {
		_ = e.state.Close()
	}
}
