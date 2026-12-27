package vitals

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	notBackKind = "not-back"

	computersLinkAgain = 10 * time.Minute
)

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodNotBack: func(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			var told nodelink.NotBack
			if err := json.Unmarshal(body, &told); err != nil || told.Count < 0 {
				return nil, nodelink.Errorf(nodelink.CodeInvalid, "what did not start again is not readable")
			}
			s.mutex.Lock()
			defer s.mutex.Unlock()
			s.notBack[nodeID] = told
			return struct{}{}, nil
		},
	}
}

func (s *Service) lookWhatIsMissing(ctx context.Context) ([]core.Finding, error) {
	if s.now().Sub(s.startedAt) < computersLinkAgain {
		return nil, core.ErrTooEarly
	}
	devices, err := s.devices.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the names of the computers: %w", err)
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	var findings []core.Finding
	for _, device := range devices {
		if told, isKnown := s.notBack[device.ID]; isKnown {
			findings = append(findings, aboutMissing(device, told))
		}
	}
	return findings, nil
}

func aboutMissing(device core.Device, told nodelink.NotBack) core.Finding {
	name := device.DisplayName()
	finding := core.Finding{DeviceID: device.ID, Over: wording.Say("Everything on %s runs again.", name)}
	if told.Count == 0 {
		return finding
	}
	finding.Level, finding.Keeps, finding.Sure = 1, 1, true
	finding.Title = wording.Say("%d things did not start again on %s", told.Count, name)
	finding.Detail = wording.Say("They ran before its restart: services, tmux sessions or programs with a port.")
	if told.Count == 1 {
		finding.Title = wording.Say("One thing did not start again on %s", name)
		finding.Detail = wording.Say("It ran before its restart: a service, a tmux session or a program with a port.")
	}
	finding.Action = wording.Say("Open its page to see what is missing.")
	return finding
}
