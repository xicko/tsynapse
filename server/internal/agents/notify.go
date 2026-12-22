package agents

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	pushCategory = "agents"
	pushLimit    = 200
)

type notice struct {
	approval *store.AgentApproval
	outcome  string
	deviceID string
}

func (s *Service) notify(ctx context.Context, session store.AgentSession, notice notice) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	message := core.Message{
		Title:           oneLine(session.Title, pushLimit),
		Body:            notice.outcome + " on " + s.computer(ctx, session.NodeID),
		Category:        pushCategory,
		Data:            map[string]string{"sessionId": session.ID.String()},
		ExcludeDeviceID: notice.deviceID,
	}
	if notice.approval != nil {
		message.Body = s.computer(ctx, session.NodeID) + " waits for your answer: " + notice.approval.Tool
		message.Urgent = true
		message.Data["approvalId"] = notice.approval.ID.String()
	}
	if err := s.push.Send(ctx, message); err != nil {
		s.logger.Error("an agent session was not pushed", "session", session.ID, "error", err)
	}
}

func (s *Service) computer(ctx context.Context, nodeID string) string {
	device, err := s.devices.Find(ctx, nodeID)
	if err != nil {
		return "a computer"
	}
	return shortened(hostName(device.Name), toolLimit)
}
