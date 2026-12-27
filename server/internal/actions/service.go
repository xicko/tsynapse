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
	messageCategory  = "rules"
	messageUsefulFor = 12 * time.Hour
	allAgents        = "all agents"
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
		return core.ActionTarget{Name: device.DisplayName()}, nil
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
		return core.ActionTarget{Name: shortAddress(page) + " to " + device.DisplayName()}, nil
	case core.ActionStartAgent:
		where, err := s.whereAgentWorks(ctx, action.DeviceID)
		return core.ActionTarget{Name: where + "“" + action.Task + "”", StartsAgent: true}, err
	case core.ActionPauseAgents, core.ActionResumeAgents:
		return core.ActionTarget{Name: allAgents, StartsAgent: action.Kind == core.ActionResumeAgents}, nil
	default:
		return core.ActionTarget{Name: action.Text}, nil
	}
}

func (s *Service) whereAgentWorks(ctx context.Context, deviceID string) (string, error) {
	if deviceID == "" {
		return "", nil
	}
	device, err := s.devices.Find(ctx, deviceID)
	if err != nil {
		return "", err
	}
	return "on " + device.DisplayName() + " ", nil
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

func (s *Service) Preview(ctx context.Context, action core.Action) (string, error) {
	target, err := s.Target(ctx, action)
	if err != nil {
		return "", err
	}
	switch action.Kind {
	case core.ActionWake:
		return "Wakes " + target.Name, s.hands.Waker.Wakeable(ctx, action.DeviceID)
	case core.ActionRunJob:
		return "Runs " + target.Name, s.hands.Jobs.MayStart(ctx, uuid.MustParse(action.JobID))
	case core.ActionRing:
		return "Rings " + target.Name, s.hands.Ringer.Ringable(ctx, action.DeviceID)
	case core.ActionSendPage:
		return "Sends " + target.Name, s.hands.Pages.TakesPages(ctx, action.DeviceID)
	case core.ActionStartAgent:
		return "Asks an agent " + target.Name, s.hands.Agents.WhyNoAgent(ctx, action.DeviceID)
	case core.ActionPauseAgents:
		return "Pauses " + target.Name, nil
	case core.ActionResumeAgents:
		return "Lets " + target.Name + " go on", nil
	default:
		return "Sends “" + target.Name + "”", nil
	}
}

func (s *Service) Run(ctx context.Context, source core.ActionSource, action core.Action) (core.Deed, error) {
	target, err := s.Target(ctx, action)
	if err != nil {
		return core.Deed{}, err
	}
	switch action.Kind {
	case core.ActionWake:
		return core.Deed{Said: "Waking " + target.Name, Effects: comesOn(action.DeviceID)}, s.hands.Waker.Wake(ctx, action.DeviceID)
	case core.ActionRunJob:
		computerID, err := s.hands.Jobs.Start(ctx, uuid.MustParse(action.JobID), source)
		return core.Deed{Said: "Started " + target.Name, Effects: worksOn(action.JobID, computerID)}, err
	case core.ActionRing:
		return core.Deed{Said: "Rang " + target.Name}, s.hands.Ringer.Ring(ctx, action.DeviceID, wording.AsIs(source.Name))
	case core.ActionSendPage:
		return core.Deed{Said: "Sent " + target.Name, Effects: isShown(source.Name + " " + action.URL)}, s.hands.Pages.SendPage(ctx, action.DeviceID, action.URL, source.Name)
	case core.ActionStartAgent:
		said, err := s.startAgent(ctx, source, action)
		return core.Deed{Said: said}, err
	case core.ActionPauseAgents:
		return core.Deed{Said: "Paused " + target.Name}, s.hands.Pauser.PauseAgents(ctx)
	case core.ActionResumeAgents:
		return core.Deed{Said: "Let " + target.Name + " go on"}, s.hands.Pauser.ResumeAgents(ctx)
	default:
		return core.Deed{Said: "Sent a message", Effects: isShown(source.Name + " " + action.Text)}, s.push.Send(ctx, core.Message{
			Title:      wording.AsIs(source.Name),
			Body:       wording.AsIs(action.Text),
			Category:   messageCategory,
			Key:        source.Key,
			Data:       source.Data,
			Urgent:     true,
			OnlyPushed: true,
			ExpiresAt:  s.now().Add(messageUsefulFor),
		})
	}
}

func (s *Service) startAgent(ctx context.Context, source core.ActionSource, action core.Action) (string, error) {
	task := core.AgentTask{Text: action.Task, Title: action.Task, NodeID: action.DeviceID, OnlyHere: action.DeviceID != ""}
	if task.NodeID == "" {
		task.NodeID = source.DeviceID
	}
	if source.Happened != "" {
		task.Text += "\n\nA rule of the owner asks this, because " + source.Happened + ". Nobody may be there to answer at once."
	}
	place, err := s.hands.Agents.StartAgent(ctx, task)
	if err != nil {
		return "", err
	}
	return "Asked " + place, nil
}
