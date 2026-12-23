package adb

import (
	"context"
	_ "embed"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
)

//go:embed unlock.sh
var unlockScript string

//go:embed typing.sh
var typingFunctions string

const (
	exitHidden  = 3
	exitLocked  = 4
	exitUnknown = 5

	guessedPort = "the hub found this ADB port by trying it, and another app could be the one that answers. Type the port once to confirm it"
)

var unlockProblems = map[int]error{
	exitHidden:  core.Problem(http.StatusBadGateway, hiddenScreen, "The phone did not confirm that its lock screen is in front, so unlocking stopped."),
	exitLocked:  core.Problem(http.StatusConflict, stillLocked, "Still locked. The PIN was wrong, or the phone makes you wait after several wrong ones."),
	exitUnknown: core.Problem(http.StatusBadGateway, lockUnknown, "The PIN was sent, but the phone does not say whether it is open."),
}

type keystrokes struct {
	arguments []string
	input     string
	problems  map[int]error
}

func (s *Service) unlock(ctx context.Context, input *UnlockDeviceInput) (*core.Empty, error) {
	unlocking := keystrokes{
		arguments: []string{"shell", unlockScript},
		input:     input.Body.PIN + "\n",
		problems:  unlockProblems,
	}
	return s.send(ctx, input.DeviceID, "adb.unlock", unlocking)
}

func (s *Service) sendInput(ctx context.Context, input *DeviceInputInput) (*core.Empty, error) {
	typed, problem := keystrokesFor(input)
	if problem != "" {
		return nil, huma.Error422UnprocessableEntity(problem)
	}
	return s.send(ctx, input.DeviceID, "adb.input", typed)
}

func (s *Service) send(ctx context.Context, deviceID, action string, typed keystrokes) (*core.Empty, error) {
	device, err := s.find(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	if device.guessed && typed.input != "" {
		s.record(ctx, action, device.deviceID, core.Refused)
		return nil, core.Problem(http.StatusConflict, unconfirmed, guessedPort)
	}
	err = s.typeOn(ctx, device, typed)
	s.record(ctx, action, device.deviceID, outcomeOf(err))
	if err != nil {
		return nil, err
	}
	return &core.Empty{}, nil
}

func (s *Service) typeOn(ctx context.Context, device target, typed keystrokes) error {
	release, err := s.typing.acquire(ctx, device.deviceID)
	if err != nil {
		return core.NodeError(err)
	}
	defer release()
	_, result, err := s.perform(ctx, device, order{arguments: typed.arguments, input: typed.input, finishes: true})
	problem, isKnown := typed.problems[result.ExitCode]
	switch {
	case err != nil:
		return err
	case result.TimedOut:
		return core.Problem(http.StatusGatewayTimeout, unfinished, "The phone did not finish in time, so nobody knows how much of it arrived.")
	case result.ExitCode == 0:
		return nil
	case isLostBefore(result):
		return errNotReady()
	case isKnown:
		return problem
	default:
		return huma.NewError(http.StatusBadGateway, "the device did not accept the input")
	}
}

func keystrokesFor(input *DeviceInputInput) (keystrokes, string) {
	body := input.Body
	switch body.Kind {
	case "key":
		if body.Key == "" {
			return keystrokes{}, "a key press needs a key"
		}
		return keystrokes{arguments: []string{"shell", "input", "keyevent", keyCode(body.Key)}}, ""
	case "tap":
		return keystrokes{arguments: numbers("tap", body.X, body.Y)}, ""
	case "swipe":
		arguments := numbers("swipe", body.X, body.Y, body.ToX, body.ToY)
		if body.Duration > 0 {
			arguments = append(arguments, strconv.Itoa(body.Duration))
		}
		return keystrokes{arguments: arguments}, ""
	default:
		return typeText(body.Text)
	}
}

func keyCode(key string) string {
	const prefix = "KEYCODE_"
	if _, err := strconv.Atoi(key); err == nil || strings.HasPrefix(key, prefix) {
		return key
	}
	return prefix + key
}

func numbers(command string, values ...int) []string {
	arguments := []string{"shell", "input", command}
	for _, value := range values {
		arguments = append(arguments, strconv.Itoa(value))
	}
	return arguments
}

func typeText(text string) (keystrokes, string) {
	if text == "" {
		return keystrokes{}, "typing needs a text"
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var steps []string
	var lines strings.Builder
	start := 0
	typeUntil := func(end int) {
		if start < end {
			steps = append(steps, "type_line")
			lines.WriteString(text[start:end] + "\n")
		}
		start = end
	}
	for index, character := range text {
		switch {
		case character == '\n':
			typeUntil(index)
			steps = append(steps, "press KEYCODE_ENTER")
			start++
		case character == '\t':
			typeUntil(index)
			steps = append(steps, "press KEYCODE_TAB")
			start++
		case unicode.IsControl(character):
			return keystrokes{}, "the text contains a control character that cannot be typed"
		case character == 's' && strings.HasSuffix(text[start:index], "%"):
			typeUntil(index)
		}
	}
	typeUntil(len(text))
	return keystrokes{arguments: []string{"shell", typingFunctions + strings.Join(steps, " && ")}, input: lines.String()}, ""
}
