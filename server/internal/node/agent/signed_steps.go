package agent

import (
	"cmp"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/commandline/danger"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/ownerkey"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	claudePowerShell = "PowerShell"
	usualTemporary   = "/tmp"
	longestSigned    = 1_000

	unreadableStep = "this computer protects dangerous steps and cannot tell what this command runs. Write out each program and path in Bash, or save it as a file first"
	longStep       = "this command is dangerous and too long to sign. Run the dangerous part as a short command of its own"
	unsignedStep   = "this dangerous step needs a fingerprint on the phone of the owner"
	refusedDetail  = "refused, because this computer protects dangerous steps and cannot read this command"
)

var claudeStepTools = []string{claudeShell, claudePowerShell, "Monitor"}

var errNoStep = nodelink.Errorf(nodelink.CodeNotFound, "this request does not wait any more")

type shellText struct {
	line   string
	folder string
	isOpen bool
}

type dangerousStep struct {
	line     string
	folder   string
	isSigned bool
}

func claudeShellText(request permissionRequest, fields []field) shellText {
	if !slices.Contains(claudeStepTools, request.Tool) {
		return shellText{}
	}
	at := slices.IndexFunc(fields, func(field field) bool { return field.name == "command" })
	if at < 0 {
		return shellText{}
	}
	return shellText{line: fields[at].value, folder: request.Folder, isOpen: request.Tool == claudePowerShell}
}

func (s *session) guardsSteps() bool {
	return s.consent != nil && s.consent.guardsSteps()
}

func (s *session) dangersOf(asked asking) []danger.Kind {
	if asked.shell.line == "" || !s.guardsSteps() {
		return nil
	}
	if asked.shell.isOpen {
		return []danger.Kind{danger.Unreadable}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		s.logger.Warn("the home folder is not known, so what lies in it counts as elsewhere", "error", err)
	}
	return danger.In(asked.shell.line, danger.Place{
		Folder: cmp.Or(asked.shell.folder, s.directory), Root: cmp.Or(s.copy.top, s.directory), Home: home, Temporary: []string{os.TempDir(), usualTemporary},
	})
}

func (s *session) adviceInstead(asked asking, dangers []danger.Kind) string {
	switch {
	case slices.Contains(dangers, danger.Unreadable):
		s.mutex.Lock()
		s.add(nodelink.AgentEvent{Kind: "state", Tool: shorten.Bytes(visible(asked.tool), nameLimit), Detail: refusedDetail}, true)
		s.mutex.Unlock()
		return unreadableStep
	case len(dangers) > 0 && utf8.RuneCountInString(visible(asked.shell.line)) > longestSigned:
		return longStep
	}
	return ""
}

func (s *session) opensStep(approvalID string, asked asking) (closes func()) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.steps == nil {
		s.steps = map[string]*dangerousStep{}
	}
	s.steps[approvalID] = &dangerousStep{line: visible(asked.shell.line), folder: cmp.Or(asked.shell.folder, s.directory)}
	return func() {
		s.mutex.Lock()
		defer s.mutex.Unlock()
		delete(s.steps, approvalID)
	}
}

func (s *session) step(approvalID string) (found dangerousStep, waits bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if step := s.steps[approvalID]; step != nil {
		return *step, true
	}
	return dangerousStep{}, false
}

func (s *session) decideStep(ctx context.Context, asked asking) (decision nodelink.AgentDecision, isDangerous bool) {
	if len(s.dangersOf(asked)) == 0 {
		return nodelink.AgentDecision{}, false
	}
	if s.planning.Load() {
		return nodelink.AgentDecision{Reason: unplanned}, true
	}
	return s.decide(ctx, asked), true
}

func (e *Executor) askForStep(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentStepAsk
	if json.Unmarshal(body, &request) != nil {
		return nil, errUnknownWishes
	}
	running, err := e.runningAs(request.SessionID, request.Run)
	if err != nil {
		return nil, err
	}
	step, waits := running.step(request.ApprovalID)
	if !waits {
		return nil, errNoStep
	}
	about := wording.Say("%s in the folder “%s”", step.line, folderInWords(step.folder))
	return e.questionFor(ctx, running, request.PublicKey, ownerkey.Statement{
		Action: ownerkey.DangerousStep, Subject: request.ApprovalID, About: about.In(wording.Nearest(request.Language)),
	})
}

func (e *Executor) signStep(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentSignStep
	if json.Unmarshal(body, &request) != nil {
		return nil, errUnknownWishes
	}
	running, err := e.runningAs(request.SessionID, request.Run)
	if err != nil {
		return nil, err
	}
	if _, waits := running.step(request.ApprovalID); !waits {
		return nil, errNoStep
	}
	if err := e.isAgreed(ownerkey.DangerousStep, request.ApprovalID, request.Signature); err != nil {
		return nil, err
	}
	running.mutex.Lock()
	defer running.mutex.Unlock()
	step := running.steps[request.ApprovalID]
	if step == nil {
		return nil, errNoStep
	}
	step.isSigned = true
	return struct{}{}, nil
}

func (e *Executor) stepGuard(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentStepGuardAsk
	if json.Unmarshal(body, &request) != nil {
		return nil, errUnknownWishes
	}
	program, err := os.Executable()
	if err != nil {
		return nil, err
	}
	told := nodelink.AgentStepGuard{IsOn: e.consent.guardsSteps(), Program: program}
	if told.IsOn {
		keys, err := e.consent.keys(ownerkey.DangerousStep)
		if err != nil {
			return nil, nodelink.Errorf(nodelink.CodeUnavailable, "%s", whyNoKey(err))
		}
		told.KnowsKey = isAmong(keys, request.PublicKey)
	}
	return told, nil
}

func dangerNames(dangers []danger.Kind) []string {
	names := make([]string, 0, len(dangers))
	for _, kind := range dangers {
		names = append(names, string(kind))
	}
	return names
}
