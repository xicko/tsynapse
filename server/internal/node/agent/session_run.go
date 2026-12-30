package agent

import (
	"sync/atomic"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (s *session) runOf(program string, request nodelink.AgentStart, directory string) run {
	planning := &atomic.Bool{}
	planning.Store(request.Plans)
	s.planning = planning
	settings := run{
		sessionID:   s.id,
		attachments: s.attachments.folderOf(s.id),
		program:     program,
		directory:   directory,
		model:       request.Model,
		effort:      request.Effort,
		policy:      request.ApprovalPolicy,
		resumeToken: request.ResumeToken,
		startsAnew:  request.Recap != "",
		withoutAuto: s.withoutAuto,
		suggests:    s.suggests,
		titles:      request.Titles,
		patience:    s.timing.answer,
		goOn:        request.GoOn,
		asks:        request.Asks || request.Plans,
		deviceID:    request.DeviceID,
		planning:    planning,
		report:      s,
		live:        s,
		limits:      s.limits,
		skills:      s.skills,
		serversOff:  othersThanOurs(request.MCPServersOff),
		decide:      s.decide,
		crew:        s.openCrew(request),

		queueProgram: s.queueProgram,
		repository:   s.copy.main,
		lacksOption:  s.lacksOption,
		fork:         request.Fork,
	}
	if s.guardsSteps() {
		settings.decideStep = s.decideStep
	}
	settings.requests = newClaudeRequests(s.timing.hook, settings.consents)
	settings.loops = &claudeLoops{report: s}
	settings.loops.stop(request.StoppedLoops, false)
	return settings
}
