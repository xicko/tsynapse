package agents

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	simulatedPictureSide = 1200
	simulatedGrace       = 5 * time.Second

	touchKey   = "key"
	touchTap   = "tap"
	touchSwipe = "swipe"
	touchText  = "text"
	keyPrefix  = "KEYCODE_"

	appEndedAtStart = "The app ended while it started. read_app_log shows why."
	nothingToOpen   = "This app is not on the simulated phone, or it has nothing to open."
	noInput         = "The simulated phone did not accept the input."
	noChoice        = "The simulated phone did not accept this file."
	noPermit        = "The simulated phone did not accept this answer."
	whereComputer   = "For the app, your computer is at %s. A server that the app needs has to listen there, or on all addresses."
)

func (n *nodeHandlers) simulates(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var told nodelink.AgentSimulates
	if err := json.Unmarshal(body, &told); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the report is not valid")
	}
	if before, _ := n.service.simulators.Swap(n.nodeID, told.IsOffered); before != told.IsOffered {
		n.service.PhonesChanged()
	}
	return nil, nil
}

func (s *Service) simulatesOn(nodeID string) bool {
	offered, _ := s.simulators.Load(nodeID)
	return offered == true && s.isLinked(nodeID)
}

type simulatedPhone struct {
	service   *Service
	sessionID uuid.UUID
	phoneID   string
}

func (s *Service) SimulatedPhone(sessionID, useID uuid.UUID) core.PhoneHands {
	return simulatedPhone{service: s, sessionID: sessionID, phoneID: useID.String()}
}

func (s *Service) EndSimulated(ctx context.Context, useID uuid.UUID, nodeID string) {
	if !s.isLinked(nodeID) {
		return
	}
	if err := s.call(ctx, simulatedGrace, nodeID, nodelink.MethodAgentEndSimulated, nodelink.AgentSimulated{PhoneID: useID.String()}, nil); err != nil {
		s.logger.Warn("a simulated phone stays until nobody used it for a while", "use", useID, "error", err)
	}
}

func (p simulatedPhone) WakeForAgent(context.Context, string) error {
	return nil
}

func (p simulatedPhone) LookForAgent(ctx context.Context, nodeID string) (nodelink.ADBLook, error) {
	var look nodelink.ADBLook
	err := p.service.call(ctx, nodelink.LongestLook+simulatedGrace, nodeID, nodelink.MethodAgentLookSimulated, nodelink.AgentSimulatedLook{PhoneID: p.phoneID, LongestSide: simulatedPictureSide}, &look)
	switch {
	case err != nil:
		return look, core.NodeError(err)
	case look.Width < 1 || look.Height < 1 || look.ScreenWidth < 1 || look.ScreenHeight < 1:
		return look, huma.NewError(http.StatusBadGateway, "The simulated phone did not show its screen.")
	default:
		return look, nil
	}
}

func (p simulatedPhone) TouchForAgent(ctx context.Context, nodeID string, touches ...core.PhoneTouch) error {
	var commands [][]string
	for _, touch := range touches {
		commands = append(commands, inputFor(touch)...)
	}
	return p.do(ctx, nodeID, noInput, commands...)
}

func (p simulatedPhone) OpenForAgent(ctx context.Context, nodeID, app string) error {
	return p.do(ctx, nodeID, nothingToOpen, []string{"am", "start", "-a", "android.intent.action.MAIN", "-c", "android.intent.category.LAUNCHER", app})
}

func (p simulatedPhone) do(ctx context.Context, nodeID, otherwise string, commands ...[]string) error {
	var done nodelink.AgentSimulatedDone
	patience := time.Duration(len(commands))*nodelink.LongestSimulatedStep + simulatedGrace
	if err := p.service.call(ctx, patience, nodeID, nodelink.MethodAgentDoSimulated, nodelink.AgentSimulatedSteps{PhoneID: p.phoneID, Commands: commands}, &done); err != nil {
		return core.NodeError(err)
	}
	if done.IsRefused {
		return huma.Error409Conflict(otherwise)
	}
	return nil
}

func (p simulatedPhone) InstallForAgent(ctx context.Context, nodeID string, file core.PhoneFile) (note string, err error) {
	ctx, cancel := context.WithTimeout(ctx, nodelink.LongestInstall)
	defer cancel()
	session, err := p.service.find(ctx, p.sessionID)
	if err != nil {
		return "", err
	}
	var installed nodelink.AgentSimulatedInstalled
	here := nodelink.AgentSimulatedInstallHere{PhoneID: p.phoneID, SessionID: session.ID.String(), Run: session.Run, File: file.Path}
	err = p.service.nodes.Call(ctx, nodeID, nodelink.MethodAgentInstallHere, here, &installed)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		build, problem := file.Open(ctx)
		if problem != nil {
			return "", problem
		}
		defer func() { _ = build.Content.Close() }()
		err = p.sendBuild(ctx, nodeID, build, &installed)
	}
	if err != nil {
		return "", core.NodeError(err)
	}
	if installed.HasEnded {
		return "", huma.Error409Conflict(appEndedAtStart)
	}
	if installed.Computer != "" {
		note = strings.Replace(whereComputer, "%s", installed.Computer, 1)
	}
	return note, core.InstallProblem(installed.Problem)
}

func (p simulatedPhone) sendBuild(ctx context.Context, nodeID string, build core.PhoneBuild, installed *nodelink.AgentSimulatedInstalled) error {
	stream, err := p.service.nodes.Open(ctx, nodeID, nodelink.MethodAgentInstallSimulated, nodelink.AgentSimulatedInstall{PhoneID: p.phoneID, SessionID: p.sessionID.String()})
	if err != nil {
		return err
	}
	defer stream.Close()
	if err := nodelink.SendBuild(ctx, stream, build.Content, build.SizeBytes); err != nil {
		return err
	}
	return stream.Result(ctx, installed)
}

func (p simulatedPhone) PickForAgent(ctx context.Context, nodeID, file string) error {
	var done nodelink.AgentSimulatedDone
	asked := nodelink.AgentSimulatedPick{PhoneID: p.phoneID, SessionID: p.sessionID.String(), File: file}
	if err := p.service.call(ctx, 2*nodelink.LongestSimulatedStep+simulatedGrace, nodeID, nodelink.MethodAgentPickSimulated, asked, &done); err != nil {
		return core.NodeError(err)
	}
	if done.IsRefused {
		return huma.Error409Conflict(noChoice)
	}
	return nil
}

func (p simulatedPhone) PermitForAgent(ctx context.Context, nodeID string, allows bool) error {
	var done nodelink.AgentSimulatedDone
	asked := nodelink.AgentSimulatedPermit{PhoneID: p.phoneID, Allow: allows}
	if err := p.service.call(ctx, nodelink.LongestSimulatedStep+simulatedGrace, nodeID, nodelink.MethodAgentPermitSimulated, asked, &done); err != nil {
		return core.NodeError(err)
	}
	if done.IsRefused {
		return huma.Error409Conflict(noPermit)
	}
	return nil
}

func (p simulatedPhone) LogForAgent(ctx context.Context, nodeID, _ string, lines int) (string, error) {
	var log nodelink.AgentSimulatedLog
	err := p.service.call(ctx, nodelink.LongestSimulatedStep, nodeID, nodelink.MethodAgentLogSimulated, nodelink.AgentSimulatedLogAsk{PhoneID: p.phoneID, Lines: lines}, &log)
	return log.Text, core.NodeError(err)
}

func inputFor(touch core.PhoneTouch) [][]string {
	switch touch.Kind {
	case touchTap:
		return [][]string{inputAt(touchTap, touch.X, touch.Y)}
	case touchSwipe:
		return [][]string{inputAt(touchSwipe, touch.X, touch.Y, touch.ToX, touch.ToY, touch.Milliseconds)}
	case touchKey:
		return [][]string{pressed(touch.Key)}
	case touchText:
		return typed(touch.Text)
	default:
		return nil
	}
}

func inputAt(command string, numbers ...int) []string {
	words := []string{"input", command}
	for _, number := range numbers {
		words = append(words, strconv.Itoa(number))
	}
	return words
}

func pressed(key string) []string {
	return []string{"input", "keyevent", keyPrefix + key}
}

func typed(text string) [][]string {
	var commands [][]string
	for line := range strings.SplitAfterSeq(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		content, hasEnd := strings.CutSuffix(line, "\n")
		for index, part := range strings.Split(content, "\t") {
			if index > 0 {
				commands = append(commands, pressed("TAB"))
			}
			for _, piece := range withoutSpaceSign(part) {
				commands = append(commands, []string{"input", touchText, piece})
			}
		}
		if hasEnd {
			commands = append(commands, pressed("ENTER"))
		}
	}
	return commands
}

func withoutSpaceSign(text string) []string {
	pieces := strings.SplitAfter(text, "%")
	for index := 1; index < len(pieces); index++ {
		if !strings.HasPrefix(pieces[index], "s") {
			pieces[index-1] += pieces[index]
			pieces = slices.Delete(pieces, index, index+1)
			index--
		}
	}
	return slices.DeleteFunc(pieces, func(piece string) bool { return piece == "" })
}
