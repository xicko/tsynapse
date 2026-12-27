package jobs

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	commandAction  = "job.command.run"
	answerPatience = 30 * time.Second
	windows        = "windows"
)

var errNobody = huma.Error403Forbidden("a command belongs to a person, and this device has no login")

type commandEnd struct {
	exitCode *int64
	output   string
	leftOut  int64
}

func personOf(ctx context.Context) (identity.Caller, error) {
	caller, found := identity.FromContext(ctx)
	if !found || caller.Login == "" || len(caller.Tags) > 0 {
		return identity.Caller{}, errNobody
	}
	return caller, nil
}

func (d *definition) checkCommand(found *problems) {
	const command = "parameters.command"
	given := d.parameters
	found.add("parameters.message", refuseUnused(given.Message))
	found.add("parameters.since", refuseUnused(given.Since))
	found.add("parameters.url", refuseUnused(given.URL))
	if given.Command == nil {
		found.add(command, "expected a command")
		return
	}
	found.add(command+".line", refuseBlank(given.Command.Line))
	found.add(command+".line", refuseHidden(given.Command.Line, "\n\t"))
	found.add(command+".folder", refuseHidden(given.Command.Folder, ""))
}

func refuseHidden(text, allowed string) string {
	isHidden := func(character rune) bool {
		return !unicode.IsPrint(character) && !strings.ContainsRune(allowed, character)
	}
	if strings.ContainsFunc(text, isHidden) {
		return "expected text without hidden characters"
	}
	return ""
}

func (s *Service) checkComputer(ctx context.Context, nodeID string) error {
	var found problems
	computer, err := s.dependencies.Devices.Find(ctx, nodeID)
	switch {
	case errors.Is(err, core.ErrNotFound):
		found.add("parameters.command.nodeId", "there is no such computer")
	case err != nil:
		return fmt.Errorf("find the computer of a command: %w", err)
	case computer.BelongsToOther:
		found.add("parameters.command.nodeId", "this computer belongs to somebody else")
	}
	return found.result()
}

func (s *Service) pressCommand(ctx context.Context, jobID uuid.UUID, why cause) (store.JobRun, error) {
	if _, err := personOf(ctx); err != nil {
		return store.JobRun{}, err
	}
	run, err := s.requestStart(ctx, jobID, why)
	if err == nil {
		s.noteCommand(ctx, commandAction, jobID)
	}
	return run, err
}

func (s *Service) runCommand(ctx context.Context, job store.Job, run store.JobRun, wanted *JobCommand, why cause) outcome {
	if wanted == nil {
		return outcome{failed: true, message: "the parameters could not be read"}
	}
	if run.Trigger == triggerSchedule || why.isReturn() {
		s.noteCommand(ctx, commandAction, job.ID)
	}
	call := commandCall{job: job, run: run, wanted: wanted, waitHours: wanted.WaitHours, isBack: why.isReturn()}
	if why.waitHours > 0 {
		call.waitHours = why.waitHours
	}
	result, told := s.commandOutcome(ctx, call)
	isKnown := result.waits && (run.WaitUntil != nil || why.waitHours > 0)
	if ctx.Err() != nil || isKnown || !result.failed && nobodyWaits(run) {
		return result
	}
	if sent := s.push(ctx, job, run.ID, told, ""); sent.failed {
		s.dependencies.Logger.Warn("a command ended without a message", "job", job.ID, "reason", sent.message)
	}
	return result
}

func nobodyWaits(run store.JobRun) bool {
	return run.Trigger == triggerSchedule || run.Trigger == string(core.SourceRule)
}

func (s *Service) commandOutcome(ctx context.Context, call commandCall) (result outcome, told string) {
	job, wanted := call.job, call.wanted
	failed := func(reason string) (outcome, string) {
		return outcome{failed: true, message: reason}, "Did not run: " + reason
	}
	if !s.dependencies.StillAllows(makerOf(job)) {
		return failed("the login that allowed it may not use this hub any more")
	}
	computer, err := s.dependencies.Devices.Find(ctx, wanted.NodeID)
	if errors.Is(err, core.ErrNotFound) {
		return failed("its computer is not on the tailnet any more")
	}
	if err != nil {
		s.dependencies.Logger.Error("find the computer of a command", "job", job.ID, "error", err)
		return failed("its computer could not be read")
	}
	name := core.ShortName(computer.Name)
	call.computer = computer
	live, end := s.live.begin(call.run.ID)
	defer end()
	ran, err := s.callAwake(ctx, call, live.hear)
	if err == nil {
		return outcomeOf(ran, name)
	}
	if errors.Is(err, errWaitsNoLonger) {
		return outcome{waits: true}, ""
	}
	reason := whyNotRun(err, name)
	if ctx.Err() != nil {
		reason = whyStopped(ctx)
	}
	if didNotStart(err) && s.letWait(ctx, call, reason) {
		return outcome{waits: true}, whenItRuns(name, wanted)
	}
	result, told = failed(reason)
	result.away = didNotStart(err) && ctx.Err() == nil
	printed := live.shown()
	if printed.Text != "" {
		result.command = &commandEnd{output: printed.Text, leftOut: printed.LeftOut}
	}
	if printed.Text != "" || mayHaveRun(err) {
		told = "Broke off on " + name
	}
	return result, told
}

func didNotStart(err error) bool {
	var asleep *stillAsleepError
	return errors.Is(err, nodelink.ErrDisconnected) || errors.As(err, &asleep)
}

func whenItRuns(name string, wanted *JobCommand) string {
	if wanted.AsksFirst {
		return name + " is away. It asks again when it is back"
	}
	return name + " is away. It runs when it is back"
}

func mayHaveRun(err error) bool {
	return errors.Is(err, errBroke) || errors.Is(err, context.DeadlineExceeded)
}

func whyStopped(ctx context.Context) string {
	if errors.Is(context.Cause(ctx), errStoppedByHand) {
		return "it was stopped"
	}
	return stoppedMessage
}

func (s *Service) callComputer(ctx context.Context, computer core.Device, wanted *JobCommand, hear func(nodelink.TerminalPart)) (nodelink.TerminalRan, error) {
	ctx, cancel := context.WithTimeout(ctx, nodelink.LongestWatchedCommand+answerPatience)
	defer cancel()
	return s.ask(ctx, computer.ID, nodelink.TerminalRun{
		Folder:  wanted.Folder,
		Command: inShell(computer.OS, wanted.Line),
		Seconds: int(nodelink.LongestWatchedCommand / time.Second),
		Watched: true,
	}, hear)
}

func inShell(system, line string) []string {
	if strings.EqualFold(system, windows) {
		return []string{"powershell.exe", "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", line}
	}
	return []string{"sh", "-c", line}
}

func whyNotRun(err error, name string) string {
	var refused *nodelink.Error
	var asleep *stillAsleepError
	switch {
	case errors.As(err, &asleep):
		return name + " is not connected, and " + asleep.reason
	case errors.Is(err, nodelink.ErrDisconnected):
		return name + " is not connected"
	case errors.Is(err, errBroke):
		return "the connection to " + name + " broke, and with it the command ended"
	case errors.Is(err, context.DeadlineExceeded):
		return name + " did not answer"
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return core.TooOld(name, "run a saved command")
	case errors.As(err, &refused):
		return refused.Message
	default:
		return name + " could not be asked"
	}
}

func longTime(took time.Duration) string {
	if hours := took.Round(time.Hour); hours >= 2*time.Hour {
		return fmt.Sprintf("%d hours", hours/time.Hour)
	}
	return fmt.Sprintf("%d minutes", took.Round(time.Minute)/time.Minute)
}

func outcomeOf(ran nodelink.TerminalRan, name string) (result outcome, told string) {
	text := plainText(ran.Output)
	exitCode := int64(ran.ExitCode)
	end := commandEnd{exitCode: &exitCode, output: text, leftOut: ran.LeftOut}
	result = outcome{message: lastLine(text), command: &end}
	switch {
	case ran.TimedOut:
		limit := "after " + longTime(time.Duration(ran.Milliseconds)*time.Millisecond)
		result.failed, result.message = true, "it was stopped "+limit
		return result, "Stopped on " + name + " " + limit
	case ran.ExitCode != 0:
		result.failed = true
		return result, fmt.Sprintf("Failed on %s with code %d", name, ran.ExitCode)
	default:
		return result, "Done on " + name
	}
}
