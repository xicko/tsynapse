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
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	commandAction  = "job.command.run"
	answerPatience = 30 * time.Second
	windows        = "windows"
)

var errNobody = huma.Error403Forbidden("a command belongs to a person, and this device has no owner")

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

func (s *Service) commandOutcome(ctx context.Context, call commandCall) (result outcome, told wording.Text) {
	job, wanted := call.job, call.wanted
	failed := func(reason wording.Text) (outcome, wording.Text) {
		return outcome{failed: true, message: reason.String()}, didNotRun(reason)
	}
	if !s.dependencies.StillAllows(makerOf(job)) {
		return failed(wording.Say("the person who allowed it may not use this hub any more"))
	}
	computer, err := s.dependencies.Devices.Find(ctx, wanted.NodeID)
	if errors.Is(err, core.ErrNotFound) {
		return failed(wording.Say("its computer is not on the tailnet any more"))
	}
	if err != nil {
		s.dependencies.Logger.Error("find the computer of a command", "job", job.ID, "error", err)
		return failed(wording.Say("its computer could not be read"))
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
		return outcome{waits: true}, wording.Text{}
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
		told = wording.Say("Broke off on %s", name)
	}
	return result, told
}

func didNotRun(reason wording.Text) wording.Text {
	return wording.Say("Did not run: %s", reason)
}

func didNotStart(err error) bool {
	var asleep *stillAsleepError
	return errors.Is(err, nodelink.ErrDisconnected) || errors.As(err, &asleep)
}

func whenItRuns(name string, wanted *JobCommand) wording.Text {
	if wanted.AsksFirst {
		return wording.Say("%s is offline. It asks again when it is back", name)
	}
	return wording.Say("%s is offline. It runs when it is back", name)
}

func mayHaveRun(err error) bool {
	return errors.Is(err, errBroke) || errors.Is(err, context.DeadlineExceeded)
}

func whyStopped(ctx context.Context) wording.Text {
	if errors.Is(context.Cause(ctx), errStoppedByHand) {
		return wording.Say("it was stopped")
	}
	return wording.Say("the hub stopped during this run")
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

func whyNotRun(err error, name string) wording.Text {
	var refused *nodelink.Error
	var asleep *stillAsleepError
	switch {
	case errors.As(err, &asleep):
		return wording.Say("%s is not connected, and %s", name, asleep.reason)
	case errors.Is(err, nodelink.ErrDisconnected):
		return wording.Say("%s is not connected", name)
	case errors.Is(err, errBroke):
		return wording.Say("the connection to %s broke, and with it the command ended", name)
	case errors.Is(err, context.DeadlineExceeded):
		return wording.Say("%s did not answer", name)
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return wording.Say("tsynapse on %s is too old to run a saved command. Update it under Devices.", name)
	case errors.As(err, &refused):
		return wording.Known(refused.Message)
	default:
		return wording.Say("%s could not be asked", name)
	}
}

func longTime(took time.Duration) wording.Text {
	if hours := took.Round(time.Hour); hours >= 2*time.Hour {
		return wording.Say("%d hours", hours/time.Hour)
	}
	return wording.Say("%d minutes", took.Round(time.Minute)/time.Minute)
}

func outcomeOf(ran nodelink.TerminalRan, name string) (result outcome, told wording.Text) {
	text := plainText(ran.Output)
	exitCode := int64(ran.ExitCode)
	end := commandEnd{exitCode: &exitCode, output: text, leftOut: ran.LeftOut}
	result = outcome{message: lastLine(text), command: &end}
	switch {
	case ran.TimedOut:
		limit := longTime(time.Duration(ran.Milliseconds) * time.Millisecond)
		result.failed, result.message = true, wording.Say("it was stopped after %s", limit).String()
		return result, wording.Say("Stopped on %s after %s", name, limit)
	case ran.ExitCode != 0:
		result.failed = true
		return result, wording.Say("Failed on %s with code %d", name, ran.ExitCode)
	default:
		return result, wording.Say("Done on %s", name)
	}
}
