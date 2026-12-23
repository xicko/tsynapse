package agents

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	pushCategory = "agents"
	pushLimit    = 200

	finishedOutcome = "Finished"
	stoppedOutcome  = "Stopped"
	failedOutcome   = "Failed"
)

type outcome struct {
	text     string
	deviceID string
}

func (s *Service) pushRequest(ctx context.Context, session store.AgentSession, asked store.AgentApproval) {
	s.sendPush(ctx, session, func(computer string) core.Message {
		return core.Message{
			Body:   computer + " waits for your answer: " + asked.Tool,
			Key:    approvalKey(asked),
			Urgent: true,
			EndsAt: s.expiryOf(asked),
			Data:   map[string]string{"sessionId": session.ID.String(), "approvalId": asked.ID.String()},
		}
	})
}

func approvalKey(approval store.AgentApproval) string {
	return "approval:" + approval.ID.String()
}

func (s *Service) pushOutcome(ctx context.Context, session store.AgentSession, ended outcome) {
	s.sendPush(ctx, session, func(computer string) core.Message {
		return core.Message{
			Body:            ended.text + " on " + computer,
			Key:             "session:" + session.ID.String(),
			Data:            map[string]string{"sessionId": session.ID.String()},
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
