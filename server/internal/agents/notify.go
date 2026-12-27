package agents

import (
	"context"
	"fmt"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	pushCategory = "agents"
	pushLimit    = 200

	finishedOutcome    = "Finished"
	stoppedOutcome     = "Stopped"
	failedOutcome      = "Failed"
	interruptedOutcome = "Interrupted"
	lostWorkOutcome    = "Background work ended"

	goesOnLater      = ", it goes on by itself when the computer is ready"
	waitsForComputer = ", the next message waits until it is back"
)

var (
	requestTexts = map[string]string{
		kindPermission: " waits for your answer: ",
		kindQuestion:   " asks you something",
		kindPlan:       " has a plan for you to read",
	}
	reminderTexts = map[string]string{
		kindPermission: " still waits for your answer: ",
		kindQuestion:   " still waits for your answer to a question",
		kindPlan:       " still waits for you to read its plan",
	}
)

type outcome struct {
	text       string
	then       string
	unanswered string
	deviceID   string
}

func (o outcome) on(computer string) string {
	body := o.text + " on " + computer
	if o.unanswered != "" {
		body += ", because nobody answered: " + o.unanswered
	}
	return body + o.then
}

func (s *Service) pushRequest(ctx context.Context, session store.AgentSession, asked store.AgentApproval) {
	s.pushWaiting(ctx, session, asked, requestTexts[asked.Kind])
}

func (s *Service) pushReminder(ctx context.Context, session store.AgentSession, asked store.AgentApproval) {
	s.pushWaiting(ctx, session, asked, reminderTexts[asked.Kind])
}

func (s *Service) pushWaiting(ctx context.Context, session store.AgentSession, asked store.AgentApproval, waits string) {
	if asked.Kind == kindPermission {
		waits += asked.Tool
		if asked.Helper != nil {
			waits += ", for a helper"
		}
	}
	s.sendPush(ctx, session, func(computer string) core.Message {
		return core.Message{
			Body:   computer + waits,
			Key:    approvalKey(asked),
			Urgent: true,
			EndsAt: asked.ExpiresAt,
			Data:   map[string]string{"sessionId": session.ID.String(), "approvalId": asked.ID.String()},
		}
	})
}

func (s *Service) pushSilence(ctx context.Context, session store.AgentSession, told silence) {
	s.sendPush(ctx, session, func(computer string) core.Message {
		body := fmt.Sprintf("Nothing new from %s for %d minutes", computer, int(quietAfter.Minutes()))
		if session.LastTool != "" {
			body += ", last: " + session.LastTool
		}
		if told.away {
			body = computer + " is not connected, so nobody can see what the agent does"
		}
		return core.Message{
			Body:       body,
			Key:        sessionKey(session),
			Data:       map[string]string{"sessionId": session.ID.String()},
			OnlyPushed: true,
		}
	})
}

func (s *Service) pushUndelivered(ctx context.Context, session store.AgentSession) {
	s.sendPush(ctx, session, func(computer string) core.Message {
		return core.Message{
			Body:       "Your message was not delivered to " + computer,
			Key:        sessionKey(session),
			Data:       map[string]string{"sessionId": session.ID.String()},
			OnlyPushed: true,
		}
	})
}

func (s *Service) pushDropped(ctx context.Context, session store.AgentSession, asked store.AgentApproval) {
	s.sendPush(ctx, session, func(computer string) core.Message {
		because := "the agent on " + computer + " no longer waited for it"
		if asked.Status == statusExpired {
			because = computer + " was not back in time"
		}
		return core.Message{
			Body:       "Your answer did not count, " + because,
			Key:        "answer:" + asked.ID.String(),
			Data:       map[string]string{"sessionId": session.ID.String(), "approvalId": asked.ID.String()},
			OnlyPushed: true,
		}
	})
}

func sessionKey(session store.AgentSession) string {
	return "session:" + session.ID.String()
}

func approvalKey(approval store.AgentApproval) string {
	return "approval:" + approval.ID.String()
}

func (s *Service) pushOutcome(ctx context.Context, session store.AgentSession, ended outcome) {
	if s.isHeardByManager(ctx, session) || s.goesOnWithWorkers(ctx, session, ended) {
		return
	}
	if session.OpinionOf != nil {
		s.pushOpinion(ctx, session, ended)
		return
	}
	s.tellDone(ctx, session, ended)
	data, left := map[string]string{"sessionId": session.ID.String()}, s.leftWords(ctx, session)
	if left != "" {
		data["shows"], left = showsArtifacts, ", "+left
	}
	s.sendPush(ctx, session, func(computer string) core.Message {
		return core.Message{
			Body:            ended.on(computer) + left,
			Key:             sessionKey(session),
			Data:            data,
			OnComputers:     true,
			ExcludeDeviceID: ended.deviceID,
		}
	})
}

func (s *Service) pushOpinion(ctx context.Context, opinion store.AgentSession, ended outcome) {
	said := map[string]string{finishedOutcome: " gave a second opinion", failedOutcome: " could not give a second opinion"}[ended.text]
	if said == "" {
		return
	}
	judged, err := s.find(ctx, *opinion.OpinionOf)
	if err != nil {
		s.logger.Error("find the session that an opinion is about", "session", opinion.ID, "error", err)
		return
	}
	s.sendPush(ctx, judged, func(string) core.Message {
		return core.Message{
			Body:        nameOf(opinion.Provider) + said,
			Key:         sessionKey(opinion),
			Data:        map[string]string{"sessionId": judged.ID.String()},
			OnComputers: true,
		}
	})
}

func (s *Service) sendPush(ctx context.Context, session store.AgentSession, compose func(computer string) core.Message) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	message := compose(s.computer(ctx, session.NodeID))
	allowed, firstRefusal := s.pushes.take(pushSource{nodeID: session.NodeID, urgent: message.Urgent}, s.now())
	if firstRefusal {
		s.logger.Warn("a computer causes too many push messages, some are left out", "node", session.NodeID, "urgent", message.Urgent)
	}
	if !allowed {
		return
	}
	message.Title = oneLine(s.pushTitle(ctx, session), pushLimit)
	message.Category = pushCategory
	if err := s.push.Send(ctx, message); err != nil {
		s.logger.Error("an agent session was not pushed", "session", session.ID, "error", err)
	}
}

func (s *Service) computer(ctx context.Context, nodeID string) string {
	device, err := s.devices.Find(ctx, nodeID)
	if err != nil {
		return "a computer"
	}
	return shortened(device.DisplayName(), toolLimit)
}

func (s *Service) pushTitle(ctx context.Context, session store.AgentSession) string {
	if !session.IsWorker || session.ProjectID == nil {
		return session.Title
	}
	project, err := s.queries.GetAgentProject(ctx, *session.ProjectID)
	if err != nil || projectName(project) == "" {
		return session.Title
	}
	return projectName(project) + ": " + session.Title
}
