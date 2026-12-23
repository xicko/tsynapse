package agents

import (
	"context"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	pushCategory = "agents"
	pushLimit    = 200

	settledShownFor = time.Minute

	finishedOutcome = "Finished"
	stoppedOutcome  = "Stopped"
	failedOutcome   = "Failed"
)

type outcome struct {
	text       string
	unanswered string
	deviceID   string
}

func (o outcome) on(computer string) string {
	body := o.text + " on " + computer
	if o.unanswered != "" {
		body += ", because nobody answered: " + o.unanswered
	}
	return body
}

func (s *Service) pushRequest(ctx context.Context, session store.AgentSession, asked store.AgentApproval) {
	s.pushWaiting(ctx, session, asked, " waits for your answer: ")
}

func (s *Service) pushReminder(ctx context.Context, session store.AgentSession, asked store.AgentApproval) {
	s.pushWaiting(ctx, session, asked, " still waits for your answer: ")
}

func (s *Service) pushWaiting(ctx context.Context, session store.AgentSession, asked store.AgentApproval, waits string) {
	s.sendPush(ctx, session, func(computer string) core.Message {
		message := aboutApproval(asked)
		message.Body = computer + waits + asked.Tool
		message.Urgent = true
		message.EndsAt = asked.ExpiresAt
		return message
	})
}

func (s *Service) pushSettled(ctx context.Context, session store.AgentSession, ended settled) {
	s.sendPush(ctx, session, func(computer string) core.Message {
		message := aboutApproval(ended.approval)
		message.Body = computer + " no longer waits for an answer"
		if ended.by != "" {
			message.Body = "Answered from " + ended.by
		}
		message.Quiet = true
		message.EndsAt = s.now().Add(settledShownFor)
		message.ExpiresAt = ended.approval.ExpiresAt
		return message
	})
}

func aboutApproval(approval store.AgentApproval) core.Message {
	return core.Message{
		Key:  "approval:" + approval.ID.String(),
		Data: map[string]string{"sessionId": approval.SessionID.String(), "approvalId": approval.ID.String()},
	}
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
			Body: body,
			Key:  "session:" + session.ID.String(),
			Data: map[string]string{"sessionId": session.ID.String()},
		}
	})
}

func (s *Service) pushUndelivered(ctx context.Context, session store.AgentSession) {
	s.sendPush(ctx, session, func(computer string) core.Message {
		return core.Message{
			Body: "Your message was not delivered to " + computer,
			Key:  "session:" + session.ID.String(),
			Data: map[string]string{"sessionId": session.ID.String()},
		}
	})
}

func (s *Service) pushOutcome(ctx context.Context, session store.AgentSession, ended outcome) {
	s.sendPush(ctx, session, func(computer string) core.Message {
		return core.Message{
			Body:            ended.on(computer),
			Key:             "session:" + session.ID.String(),
			Data:            map[string]string{"sessionId": session.ID.String()},
			OnComputers:     true,
			ExcludeDeviceID: ended.deviceID,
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
	message.Title = oneLine(session.Title, pushLimit)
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
