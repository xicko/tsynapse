package agents

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	errNoDevices        = crewRefusalError("You may not use the devices of the owner, because this session only reads.")
	errPlanBeforeDevice = crewRefusalError("The owner has not approved your plan yet, so you may only look at the list of devices.")
)

func (s *Service) UseDeviceTools(tools core.DeviceTools) {
	s.deviceTools = tools
}

func (s *Service) mayUseDevices(session store.AgentSession) bool {
	return s.deviceTools != nil && mostOf(session) != readOnlyPolicy
}

func (s *Service) useDevice(ctx context.Context, session store.AgentSession, ask nodelink.AgentCrewAsk) (nodelink.AgentCrewAnswer, error) {
	switch {
	case s.deviceTools == nil:
		return nodelink.AgentCrewAnswer{}, errUnknownTool
	case !s.mayUseDevices(session):
		return nodelink.AgentCrewAnswer{}, errNoDevices
	case session.Plan == planWanted && ask.Tool != nodelink.DeviceList:
		return nodelink.AgentCrewAnswer{}, errPlanBeforeDevice
	}
	approved, err := s.approvedQuestion(ctx, session, ask.ApprovalID)
	if err != nil {
		return nodelink.AgentCrewAnswer{}, err
	}
	answered, err := s.deviceTools.Use(ctx, core.DeviceAsk{SessionID: session.ID, NodeID: session.NodeID, Tool: ask.Tool, Arguments: ask.Arguments, Approved: approved, Asker: askerOf(session)})
	if err == nil && ask.Tool == nodelink.DeviceSend && answered.Recipient != nil {
		var sent nodelink.DeviceSendAsk
		if err := json.Unmarshal(ask.Arguments, &sent); err != nil {
			return nodelink.AgentCrewAnswer{}, errBadArguments
		}
		if err := s.noteSent(ctx, session, sent, *answered.Recipient); err != nil {
			return nodelink.AgentCrewAnswer{}, err
		}
	}
	return nodelink.AgentCrewAnswer{Text: answered.Text, Question: answered.Question, Recipient: answered.Recipient}, err
}

func (s *Service) approvedQuestion(ctx context.Context, session store.AgentSession, written string) (*nodelink.AgentCrewQuestion, error) {
	if written == "" {
		return nil, nil
	}
	approvalID, err := uuid.Parse(written)
	if err != nil {
		return nil, errBadArguments
	}
	approval, err := s.findApproval(ctx, approvalID)
	if errors.Is(err, errUnknownApproval) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if approval.SessionID != session.ID || approval.Status != statusAllowed {
		return nil, nil
	}
	return &nodelink.AgentCrewQuestion{Title: approval.Tool, Text: approval.Summary}, nil
}
