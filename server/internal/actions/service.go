package actions

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	messageUsefulFor = 12 * time.Hour
	longestMessage   = 500
	longestTask      = 2000
)

type Hands struct {
	Waker  core.Waker
	Jobs   core.JobStarter
	Ringer core.Ringer
	Pauser core.AgentPauser
	Pages  core.PageSender
	Agents core.AgentStarter
}

type Service struct {
	devices core.Devices
	push    core.Push
	hands   Hands
	now     func() time.Time
}

func New(dependencies core.Dependencies, hands Hands) *Service {
	return &Service{devices: dependencies.Devices, push: dependencies.Push, hands: hands, now: dependencies.Now}
}

func (s *Service) Target(ctx context.Context, action core.Action) (core.ActionTarget, error) {
	if problem := misfit(action); problem != "" {
		return core.ActionTarget{}, huma.Error422UnprocessableEntity(problem)
	}
	switch action.Kind {
	case core.ActionWake, core.ActionRing:
		device, err := s.devices.Find(ctx, action.DeviceID)
		if err != nil {
			return core.ActionTarget{}, err
		}
		return core.ActionTarget{Name: wording.AsIs(device.DisplayName())}, nil
	case core.ActionRunJob:
		jobID, err := uuid.Parse(action.JobID)
		if err != nil {
			return core.ActionTarget{}, fmt.Errorf("read the id of a job: %w", err)
		}
		return s.hands.Jobs.Startable(ctx, jobID)
	case core.ActionSendPage:
		page, err := s.hands.Pages.PageAt(action.URL)
		if err != nil {
			return core.ActionTarget{}, huma.Error422UnprocessableEntity(err.Error())
		}
		device, err := s.devices.Find(ctx, action.DeviceID)
		if err != nil {
			return core.ActionTarget{}, err
		}
		return core.ActionTarget{Name: wording.Say("%s to %s", shortAddress(page), device.DisplayName())}, nil
	case core.ActionStartAgent:
		task, err := s.taskWithItsPlace(ctx, action)
		return core.ActionTarget{Name: task, StartsAgent: true}, err
	case core.ActionPauseAgents, core.ActionResumeAgents:
		return core.ActionTarget{Name: wording.Say("all agents"), StartsAgent: action.Kind == core.ActionResumeAgents}, nil
	default:
		return core.ActionTarget{Name: wording.AsIs(action.Text)}, nil
	}
}

func (s *Service) taskWithItsPlace(ctx context.Context, action core.Action) (wording.Text, error) {
	if action.DeviceID == "" {
		return wording.AsIs("“" + action.Task + "”"), nil
	}
	device, err := s.devices.Find(ctx, action.DeviceID)
	if err != nil {
		return wording.Text{}, err
	}
	return wording.Say("on %s “%s”", device.DisplayName(), action.Task), nil
}

func shortAddress(page string) string {
	_, address, _ := strings.Cut(page, "://")
	return strings.TrimSuffix(address, "/")
}

func misfit(action core.Action) string {
	switch action.Kind {
	case core.ActionWake:
		if action.DeviceID == "" || action != (core.Action{Kind: action.Kind, DeviceID: action.DeviceID}) {
			return "waking needs a deviceId and nothing else"
		}
	case core.ActionRunJob:
		if uuid.Validate(action.JobID) != nil || action != (core.Action{Kind: action.Kind, JobID: action.JobID}) {
			return "running a job needs a jobId and nothing else"
		}
	case core.ActionRing:
		if action.DeviceID == "" || action != (core.Action{Kind: action.Kind, DeviceID: action.DeviceID}) {
			return "ringing needs a deviceId and nothing else"
		}
	case core.ActionMessage:
		if strings.TrimSpace(action.Text) == "" || strings.ContainsRune(action.Text, 0) || action != (core.Action{Kind: action.Kind, Text: action.Text}) {
			return "a message needs a text that is not blank and nothing else"
		}
		if utf8.RuneCountInString(action.Text) > longestMessage {
			return fmt.Sprintf("a message has up to %d letters", longestMessage)
		}
	case core.ActionStartAgent:
		if strings.TrimSpace(action.Task) == "" || strings.ContainsRune(action.Task, 0) || action != (core.Action{Kind: action.Kind, Task: action.Task, DeviceID: action.DeviceID}) {
			return "starting an agent needs a task that is not blank, and at most a deviceId with it"
		}
		if utf8.RuneCountInString(action.Task) > longestTask {
			return fmt.Sprintf("the task of an agent has up to %d letters", longestTask)
		}
	case core.ActionSendPage:
		if action.DeviceID == "" || action.URL == "" || action != (core.Action{Kind: action.Kind, DeviceID: action.DeviceID, URL: action.URL}) {
			return "sending a page needs a url and a deviceId and nothing else"
		}
	case core.ActionPauseAgents, core.ActionResumeAgents:
		if action != (core.Action{Kind: action.Kind}) {
			return "all agents are paused or go on together, so this needs nothing else"
		}
	default:
		return fmt.Sprintf("this hub does not know the action %q", action.Kind)
	}
	return ""
}

func (s *Service) Preview(ctx context.Context, action core.Action) (wording.Text, error) {
	target, err := s.Target(ctx, action)
	if err != nil {
		return wording.Text{}, err
	}
	switch action.Kind {
	case core.ActionWake:
		return wording.Say("Wakes %s", target.Name), s.hands.Waker.Wakeable(ctx, action.DeviceID)
	case core.ActionRunJob:
		return wording.Say("Runs %s", target.Name), s.hands.Jobs.MayStart(ctx, uuid.MustParse(action.JobID))
	case core.ActionRing:
		return wording.Say("Rings %s", target.Name), s.hands.Ringer.Ringable(ctx, action.DeviceID)
	case core.ActionSendPage:
		return wording.Say("Sends %s", target.Name), s.hands.Pages.TakesPages(ctx, action.DeviceID)
	case core.ActionStartAgent:
		return wording.Say("Asks an agent %s", target.Name), s.hands.Agents.WhyNoAgent(ctx, action.DeviceID)
	case core.ActionPauseAgents:
		return wording.Say("Pauses all agents"), nil
	case core.ActionResumeAgents:
		return wording.Say("Lets all agents go on"), nil
	default:
		return wording.Say("Sends “%s”", target.Name), nil
	}
}

func (s *Service) Run(ctx context.Context, source core.ActionSource, action core.Action) (core.Deed, error) {
	target, err := s.Target(ctx, action)
	if err != nil {
		return core.Deed{}, err
	}
	switch action.Kind {
	case core.ActionWake:
		return core.Deed{Said: wording.Say("Waking %s", target.Name), Effects: comesOn(action.DeviceID)}, s.hands.Waker.Wake(ctx, action.DeviceID)
	case core.ActionRunJob:
		computerID, err := s.hands.Jobs.Start(ctx, uuid.MustParse(action.JobID), source)
		return core.Deed{Said: wording.Say("Started %s", target.Name), Effects: worksOn(action.JobID, computerID)}, err
	case core.ActionRing:
		return core.Deed{Said: wording.Say("Rang %s", target.Name)}, s.hands.Ringer.Ring(ctx, action.DeviceID, wording.AsIs(source.Name))
	case core.ActionSendPage:
		return core.Deed{Said: wording.Say("Sent %s", target.Name), Effects: isShown(source.Name + " " + action.URL)}, s.hands.Pages.SendPage(ctx, action.DeviceID, action.URL, source.Name)
	case core.ActionStartAgent:
		said, err := s.startAgent(ctx, source, action)
		return core.Deed{Said: said}, err
	case core.ActionPauseAgents:
		return core.Deed{Said: wording.Say("Paused all agents")}, s.hands.Pauser.PauseAgents(ctx)
	case core.ActionResumeAgents:
		return core.Deed{Said: wording.Say("Let all agents go on")}, s.hands.Pauser.ResumeAgents(ctx)
	default:
		return core.Deed{Said: wording.Say("Sent a message"), Effects: isShown(source.Name + " " + action.Text)}, s.push.Send(ctx, core.Message{
			Title:      wording.AsIs(source.Name),
			Body:       wording.AsIs(action.Text),
			Category:   core.CategoryRules,
			Key:        source.Key,
			Data:       source.Data,
			Urgent:     true,
			OnlyPushed: true,
			ExpiresAt:  s.now().Add(messageUsefulFor),
		})
	}
}

func (s *Service) startAgent(ctx context.Context, source core.ActionSource, action core.Action) (wording.Text, error) {
	task := core.AgentTask{Text: action.Task, Title: action.Task, NodeID: action.DeviceID, OnlyHere: action.DeviceID != ""}
	if task.NodeID == "" {
		task.NodeID = source.DeviceID
	}
	if source.Happened != "" {
		task.Text += "\n\nA rule of the owner asks this, because " + source.Happened + ". Nobody may be there to answer at once."
	}
	place, err := s.hands.Agents.StartAgent(ctx, task)
	if err != nil {
		return wording.Text{}, err
	}
	return wording.Say("Asked %s", place), nil
}
