package adb

import (
	"context"
	_ "embed"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	exitStaysLocked = 9

	pictureSide = 1200

	staysLocked = "The phone is locked, and agents have no tool to unlock it. The owner has to unlock it, and a phone for tests should have no lock screen."
	noPictures  = "An older version of tsyn runs on %s, which cannot show a phone to agents. It has to be updated."
)

var (
	//go:embed wake.sh
	wakeScript string
	//go:embed app_log.sh
	appLogScript string

	problemsForAgents = map[int]error{
		exitStaysLocked:   core.Problem(http.StatusConflict, stillLocked, staysLocked),
		exitNotInstalled:  problemsOfApps[exitNotInstalled],
		exitNothingToOpen: problemsOfApps[exitNothingToOpen],
	}
)

func (s *Service) WakeForAgent(ctx context.Context, deviceID string) error {
	_, err := s.performForAgent(ctx, deviceID, lockScreenFunction+wakeScript, "", "The phone did not wake up.")
	return err
}

func (s *Service) TouchForAgent(ctx context.Context, deviceID string, touches ...core.PhoneTouch) error {
	script, input := lockScreenFunction+wakeScript, ""
	for _, touch := range touches {
		var wanted DeviceInputInput
		wanted.Body.Kind, wanted.Body.Key, wanted.Body.Text = touch.Kind, touch.Key, touch.Text
		wanted.Body.X, wanted.Body.Y, wanted.Body.ToX, wanted.Body.ToY = touch.X, touch.Y, touch.ToX, touch.ToY
		wanted.Body.Duration = touch.Milliseconds
		typed, problem := keystrokesFor(&wanted)
		if problem != "" {
			return huma.Error422UnprocessableEntity(problem)
		}
		script += "{ " + strings.Join(typed.arguments[1:], " ") + "; } || exit 1\n"
		input += typed.input
	}
	_, err := s.performForAgent(ctx, deviceID, script, input, "The phone did not accept the input.")
	return err
}

func (s *Service) OpenForAgent(ctx context.Context, deviceID, app string) error {
	script := lockScreenFunction + wakeScript + "package=" + app + "\naction=open\n" + actOnAppScript
	_, err := s.performForAgent(ctx, deviceID, script, "", "The phone did not open this app.")
	return err
}

func (s *Service) PickForAgent(context.Context, string, string) error {
	return huma.Error409Conflict("A real phone shows its picker on the screen. Look at the phone and tap what you want to choose.")
}

func (s *Service) PermitForAgent(context.Context, string, bool) error {
	return huma.Error409Conflict("A real phone shows this question on the screen. Look at the phone and tap the answer.")
}

func (s *Service) LogForAgent(ctx context.Context, deviceID, app string, lines int) (string, error) {
	script := "package=" + app + "\nlines=" + strconv.Itoa(lines) + "\n" + appLogScript
	return s.performForAgent(ctx, deviceID, script, "", "The phone did not show the log of this app.")
}

func (s *Service) LookForAgent(ctx context.Context, deviceID string) (nodelink.ADBLook, error) {
	var look nodelink.ADBLook
	device, err := s.findForAgent(ctx, deviceID)
	if err != nil {
		return look, err
	}
	nodeID, err := s.ready(ctx, device)
	if err != nil {
		return look, err
	}
	ctx, cancel := context.WithTimeout(ctx, nodelink.LongestLook+hubGrace)
	defer cancel()
	err = s.call(ctx, nodeID, nodelink.MethodADBLook, nodelink.ADBLookAsk{Serial: device.serial, LongestSide: pictureSide}, &look)
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return look, core.Problem(http.StatusServiceUnavailable, olderNode, fmt.Sprintf(noPictures, s.nameOf(ctx, nodeID)))
	case err != nil:
		return look, core.NodeError(err)
	case look.Width < 1 || look.Height < 1 || look.ScreenWidth < 1 || look.ScreenHeight < 1:
		return look, huma.NewError(http.StatusBadGateway, "The phone did not show its screen.")
	default:
		return look, nil
	}
}

func (s *Service) findForAgent(ctx context.Context, deviceID string) (target, error) {
	device, err := s.find(ctx, deviceID)
	if err != nil {
		return target{}, err
	}
	device = s.vouchedFor(ctx, device)
	if device.guessed {
		return target{}, core.Problem(http.StatusConflict, unconfirmed, guessedPort)
	}
	device.near = true
	return device, nil
}

func (s *Service) performForAgent(ctx context.Context, deviceID, script, input, otherwise string) (string, error) {
	device, err := s.findForAgent(ctx, deviceID)
	if err != nil {
		return "", err
	}
	release, err := s.typing.acquire(ctx, device.deviceID)
	if err != nil {
		return "", core.NodeError(err)
	}
	defer release()
	defer s.dependencies.Devices.Control(device.deviceID)()
	_, result, err := s.perform(ctx, device, order{arguments: []string{"shell", script}, input: input})
	if err != nil {
		return "", err
	}
	return result.Output, problemIn(result, problemsForAgents, otherwise)
}
