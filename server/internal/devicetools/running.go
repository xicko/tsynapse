package devicetools

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"time"

	"github.com/dustin/go-humanize"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	runTitle       = "Run a command on another computer"
	runAction      = "agent.device.run_command"
	longestCommand = 4000
	tryPatience    = 20 * time.Second
	answerPatience = 30 * time.Second

	errNoCommand   = core.AgentRefusalError("Give the program and its arguments, each on its own.")
	errLongCommand = core.AgentRefusalError("This command is too long to show to the owner. Put it into a file, send that with send_file, and run the file.")
	errRunItHere   = core.AgentRefusalError("You run on this computer. Run the command yourself.")
)

func (s *Service) run(ctx context.Context, asked core.DeviceAsk, wanted nodelink.DeviceRunAsk) (core.DeviceAnswer, error) {
	command := nodelink.CommandLine(wanted.Command)
	switch {
	case len(wanted.Command) == 0 || wanted.Command[0] == "" || wanted.Seconds < 0:
		return core.DeviceAnswer{}, errNoCommand
	case len(command)+len(wanted.Folder) > longestCommand:
		return core.DeviceAnswer{}, errLongCommand
	}
	device, err := s.named(ctx, wanted.Device)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	if device.ID == asked.NodeID {
		return core.DeviceAnswer{}, errRunItHere
	}
	name := core.ShortName(device.Name)
	if err := s.mayRunOn(ctx, device, name); err != nil {
		return core.DeviceAnswer{}, err
	}
	request := nodelink.TerminalRun{Folder: wanted.Folder, Command: wanted.Command, Seconds: wanted.Seconds, OnlyTry: true}
	tried, err := s.runOn(ctx, device.ID, tryPatience, request)
	if refusedToTry(err) {
		return core.DeviceAnswer{}, core.AgentRefusalError("This cannot run on " + name + ". The folder or the program may not be there. You are not told which one, because the owner was not asked yet.")
	}
	if err != nil {
		return core.DeviceAnswer{}, whyNotRun(err, name)
	}
	question := nodelink.AgentCrewQuestion{
		Title: runTitle, Text: strings.Join([]string{"computer: " + titled(device), "folder: " + plain(tried.Folder), "command: " + command}, "\n"), Repeatable: true,
	}
	if !isApproved(asked, question) {
		return core.DeviceAnswer{Question: &question}, nil
	}
	if err := s.audit.Record(ctx, runAction, device.ID, core.Succeeded); err != nil {
		return core.DeviceAnswer{}, fmt.Errorf("record a command of an agent: %w", err)
	}
	request.Folder, request.OnlyTry = tried.Folder, false
	ran, err := s.runOn(ctx, device.ID, nodelink.LongestCommand+answerPatience, request)
	if errors.Is(err, nodelink.ErrDisconnected) {
		return core.DeviceAnswer{}, core.AgentRefusalError("The connection to " + name + " broke while the command ran. It ends there with the connection, and nobody knows how far it came.")
	}
	if err != nil {
		return core.DeviceAnswer{}, whyNotRun(err, name)
	}
	return core.DeviceAnswer{Text: aboutRun(ran, name)}, nil
}

func (s *Service) mayRunOn(ctx context.Context, device core.Device, name string) error {
	if !device.Online {
		return core.AgentRefusalError(name + " is off. If it is a computer, wake it with wake_device first.")
	}
	computers, err := s.computers.UsedFor(ctx, nodelink.CapabilityTerminal)
	if err != nil {
		return fmt.Errorf("list where an agent may run a command: %w", err)
	}
	if !slices.Contains(computers, device.ID) {
		return core.AgentRefusalError("No command can run on " + name + ". That takes a computer with tsyn on which the owner allows a terminal.")
	}
	return nil
}

func (s *Service) runOn(ctx context.Context, nodeID string, patience time.Duration, request nodelink.TerminalRun) (nodelink.TerminalRan, error) {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	var ran nodelink.TerminalRan
	err := s.nodes.Call(ctx, nodeID, nodelink.MethodTerminalRun, request, &ran)
	return ran, err
}

func refusedToTry(err error) bool {
	var refused *nodelink.Error
	return errors.As(err, &refused) && refused.Code != nodelink.CodeUnknownMethod && refused.Code != nodelink.CodeInternal
}

func whyNotRun(err error, name string) error {
	var refused *nodelink.Error
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return core.AgentRefusalError(name + " runs an older version of tsyn, which cannot do this. The owner has to update it.")
	case errors.Is(err, nodelink.ErrDisconnected), errors.Is(err, context.DeadlineExceeded):
		return core.AgentRefusalError(name + " does not answer now. Try again later.")
	case errors.As(err, &refused) && refused.Code != nodelink.CodeInternal:
		return core.AgentRefusalError("On " + name + ": " + refused.Message + ".")
	default:
		return fmt.Errorf("run a command on another computer: %w", err)
	}
}

func aboutRun(ran nodelink.TerminalRan, name string) string {
	took := (time.Duration(ran.Milliseconds) * time.Millisecond).Round(100 * time.Millisecond).String()
	parts := []string{fmt.Sprintf("Ended on %s with exit code %d after %s.", name, ran.ExitCode, took)}
	if ran.TimedOut {
		parts[0] = "Stopped on " + name + " after " + took + ", because it took longer than it may."
	}
	switch {
	case ran.Output == "":
		parts[0] += " It printed nothing."
	case ran.LeftOut > 0:
		parts[0] += " This is the end of what it printed, without the " + humanize.BigBytes(big.NewInt(ran.LeftOut)) + " before it:"
		parts = append(parts, ran.Output)
	default:
		parts[0] += " It printed:"
		parts = append(parts, ran.Output)
	}
	return strings.Join(parts, "\n\n")
}
