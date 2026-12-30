package agents

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	pushLimit = 200

	finishedOutcome    = "Finished"
	stoppedOutcome     = "Stopped"
	failedOutcome      = "Failed"
	interruptedOutcome = "Interrupted"
	lostWorkOutcome    = "Background work ended"
	waitsOutcome       = "Waits"
	stillWaitsOutcome  = "Still waits"
	handedOverOutcome  = "Handed over"
)

var (
	goesOnLater      = wording.Say("it continues by itself when the computer is ready")
	waitsForComputer = wording.Say("the next message waits until it is back")
)

type outcome struct {
	text       string
	then       wording.Text
	unanswered string
	deviceID   string
}

func (o outcome) on(computer wording.Text) wording.Text {
	body := endedOn(o.text, computer)
	if o.unanswered != "" {
		body = wording.Say("%s, because nobody answered: %s", body, o.unanswered)
	}
	return andThen(body, o.then)
}

func endedOn(how string, computer wording.Text) wording.Text {
	switch how {
	case finishedOutcome:
		return wording.Say("Finished on %s", computer)
	case failedOutcome:
		return wording.Say("Failed on %s", computer)
	case interruptedOutcome:
		return wording.Say("Interrupted on %s", computer)
	case lostWorkOutcome:
		return wording.Say("Background work ended on %s", computer)
	case waitsOutcome:
		return wording.Say("Waits on %s", computer)
	case stillWaitsOutcome:
		return wording.Say("Still waits on %s", computer)
	case handedOverOutcome:
		return wording.Say("Handed over on %s", computer)
	default:
		return wording.Say("Stopped on %s", computer)
	}
}

func andThen(body, then wording.Text) wording.Text {
	if then.IsEmpty() {
		return body
	}
	return wording.Join([]wording.Text{body, then}, ", ")
}

func (s *Service) pushRequest(ctx context.Context, session store.AgentSession, asked store.AgentApproval) {
	s.pushWaiting(ctx, session, asked, asks)
}

func (s *Service) pushReminder(ctx context.Context, session store.AgentSession, asked store.AgentApproval) {
	s.pushWaiting(ctx, session, asked, stillAsks)
}

func (s *Service) pushWaiting(ctx context.Context, session store.AgentSession, asked store.AgentApproval, inWords func(asked store.AgentApproval, computer wording.Text) wording.Text) {
	s.sendPush(ctx, session, func(computer wording.Text) core.Message {
		return waitingMessage(asked, inWords(asked, computer))
	})
}

func waitingMessage(asked store.AgentApproval, body wording.Text) core.Message {
	return core.Message{
		Body:   body,
		Key:    approvalKey(asked),
		Urgent: true,
		EndsAt: asked.ExpiresAt,
		Data:   map[string]string{"sessionId": asked.SessionID.String(), "approvalId": asked.ID.String()},
	}
}

func asks(asked store.AgentApproval, computer wording.Text) wording.Text {
	switch asked.Kind {
	case kindQuestion:
		return wording.Say("%s asks you something", computer)
	case kindPlan:
		return wording.Say("%s has a plan for you to read", computer)
	default:
		return forWhom(asked, wording.Say("%s waits for your answer: %s", computer, toolOf(asked)))
	}
}

func stillAsks(asked store.AgentApproval, computer wording.Text) wording.Text {
	switch asked.Kind {
	case kindQuestion:
		return wording.Say("%s still waits for your answer to a question", computer)
	case kindPlan:
		return wording.Say("%s still waits for you to read its plan", computer)
	default:
		return forWhom(asked, wording.Say("%s still waits for your answer: %s", computer, toolOf(asked)))
	}
}

func toolOf(asked store.AgentApproval) wording.Text {
	if asked.Worker != nil {
		return workerTitle
	}
	return wording.AsIs(asked.Tool)
}

func forWhom(asked store.AgentApproval, told wording.Text) wording.Text {
	if asked.Helper == nil {
		return told
	}
	return wording.Say("%s, for a helper", told)
}

func (s *Service) pushSilence(ctx context.Context, session store.AgentSession, told silence) {
	s.sendPush(ctx, session, func(computer wording.Text) core.Message {
		body := wording.Say("Nothing new from %s for %d minutes", computer, int(quietAfter.Minutes()))
		if session.LastTool != "" {
			body = wording.Say("%s, last: %s", body, session.LastTool)
		}
		if told.away {
			body = wording.Say("%s is not connected, so nobody can see what the agent does", computer)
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
	s.sendPush(ctx, session, func(computer wording.Text) core.Message {
		return core.Message{
			Body:       wording.Say("Your message was not delivered to %s", computer),
			Key:        sessionKey(session),
			Data:       map[string]string{"sessionId": session.ID.String()},
			OnlyPushed: true,
		}
	})
}

func (s *Service) pushDropped(ctx context.Context, session store.AgentSession, asked store.AgentApproval) {
	s.sendPush(ctx, session, func(computer wording.Text) core.Message {
		body := wording.Say("Your answer did not count, the agent on %s no longer waited for it", computer)
		if asked.Status == statusExpired {
			body = wording.Say("Your answer did not count, %s was not back in time", computer)
		}
		return core.Message{
			Body:       body,
			Key:        "answer:" + asked.ID.String(),
			Data:       map[string]string{"sessionId": session.ID.String()},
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
	left := s.leftWords(ctx, session)
	if ended == (outcome{text: finishedOutcome}) && left.IsEmpty() && s.finishes.waits(session.ID, s.now()) {
		return
	}
	s.pushEnding(ctx, session, ended, left)
}

func (s *Service) pushEnding(ctx context.Context, session store.AgentSession, ended outcome, left wording.Text) {
	data := map[string]string{"sessionId": session.ID.String()}
	if !left.IsEmpty() {
		data["shows"] = core.ShowsArtifacts
	}
	s.sendPush(ctx, session, func(computer wording.Text) core.Message {
		return core.Message{
			Body:            andThen(ended.on(computer), left),
			Key:             sessionKey(session),
			Data:            data,
			OnComputers:     true,
			ExcludeDeviceID: ended.deviceID,
		}
	})
}

func (s *Service) pushOpinion(ctx context.Context, opinion store.AgentSession, ended outcome) {
	said := map[string]wording.Text{
		finishedOutcome: wording.Say("%s gave a second opinion", nameOf(opinion.Provider)),
		failedOutcome:   wording.Say("%s could not give a second opinion", nameOf(opinion.Provider)),
	}
	if opinion.OpinionChanges {
		said = map[string]wording.Text{
			finishedOutcome: wording.Say("%s reviewed the changes", nameOf(opinion.Provider)),
			failedOutcome:   wording.Say("%s could not review the changes", nameOf(opinion.Provider)),
		}
	}
	if said[ended.text].IsEmpty() {
		return
	}
	judged, err := s.find(ctx, *opinion.OpinionOf)
	if err != nil {
		s.logger.Error("find the session that an opinion is about", "session", opinion.ID, "error", err)
		return
	}
	s.sendPush(ctx, judged, func(wording.Text) core.Message {
		return core.Message{
			Body:        said[ended.text],
			Key:         sessionKey(opinion),
			Data:        map[string]string{"sessionId": judged.ID.String()},
			OnComputers: true,
		}
	})
}

func (s *Service) sendPush(ctx context.Context, session store.AgentSession, compose func(computer wording.Text) core.Message) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	message := compose(s.computerInWords(ctx, session.NodeID))
	allowed, firstRefusal := s.pushes.take(pushSource{nodeID: session.NodeID, urgent: message.Urgent}, s.now())
	if firstRefusal {
		s.logger.Warn("a computer causes too many push messages, some are left out", "node", session.NodeID, "urgent", message.Urgent)
	}
	if allowed {
		s.deliverPush(ctx, session, message)
	}
}

func (s *Service) deliverPush(ctx context.Context, session store.AgentSession, message core.Message) {
	message.Title = wording.AsIs(shorten.Line(s.pushTitle(ctx, session), pushLimit))
	message.Category = core.CategoryAgents
	if err := s.push.Send(ctx, message); err != nil {
		s.logger.Error("an agent session was not pushed", "session", session.ID, "error", err)
	}
}

func inOneMessage(text wording.Text) wording.Text {
	return text.Changed(func(_ wording.Language, told string) string { return shorten.Line(told, pushLimit) })
}

func (s *Service) computer(ctx context.Context, nodeID string) string {
	return s.computerInWords(ctx, nodeID).String()
}

func (s *Service) computerInWords(ctx context.Context, nodeID string) wording.Text {
	device, err := s.devices.Find(ctx, nodeID)
	if err != nil {
		return wording.Say("a computer")
	}
	return wording.AsIs(shorten.To(device.DisplayName(), toolLimit))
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
