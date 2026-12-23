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

const lockScreenHidden = 3

const guessedPort = "the hub found this ADB port by trying it, and another app could be the one that answers. Type the port once to confirm it"

type keystrokes struct {
	arguments []string
	input     string
	problems  map[int]string
}

func (s *Service) unlock(ctx context.Context, input *UnlockDeviceInput) (*core.Empty, error) {
	unlocking := keystrokes{
		arguments: []string{"shell", unlockScript},
		input:     input.Body.PIN + "\n",
		problems:  map[int]string{lockScreenHidden: "the phone did not confirm that its lock screen is in front, so unlocking stopped"},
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
		return nil, huma.Error409Conflict(guessedPort)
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
	nodeID, err := s.ready(ctx, device.serial)
	if err != nil {
		return err
	}
	result, err := s.execute(context.WithoutCancel(ctx), nodeID, device.serial, typed.input, typed.arguments)
	if err != nil {
		return err
	}
	if result.ExitCode == 0 {
		return nil
	}
	if problem, known := typed.problems[result.ExitCode]; known {
		return huma.NewError(http.StatusBadGateway, problem)
	}
	return huma.NewError(http.StatusBadGateway, "the device did not accept the input")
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
