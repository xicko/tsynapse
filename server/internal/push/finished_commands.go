package push

import (
	"context"
	"errors"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	commandCategory = "commands"
	commandKey      = "command:"
	shownOfCommand  = 80
)

type FinishedCommandInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one command. The same request sent again with it replaces the message instead of sending a second one"`
	Body           struct {
		Command     string `json:"command" minLength:"1" maxLength:"200" doc:"What was run, without anything secret"`
		ExitCode    int64  `json:"exitCode" minimum:"0" doc:"0 when it went well"`
		TookSeconds int64  `json:"tookSeconds" minimum:"0" maximum:"31536000"`
		LastLine    string `json:"lastLine,omitempty" maxLength:"500" doc:"The last line that it wrote"`
	}
}

func (s *Service) tellFinished(ctx context.Context, input *FinishedCommandInput) (*core.Empty, error) {
	caller, _ := identity.FromContext(ctx)
	ended := input.Body
	command, computer := shortened(ended.Command, shownOfCommand), core.CallerName(ctx, s.dependencies.Devices, caller)
	took := inShort(time.Duration(ended.TookSeconds) * time.Second)
	title, body := wording.Say("%s is done", command), wording.Say("%s, %s", computer, took)
	if ended.ExitCode != 0 {
		title, body = wording.Say("%s failed", command), wording.Say("%s, %s, exit code %d", computer, took, ended.ExitCode)
	}
	if ended.LastLine != "" {
		body = wording.Join([]wording.Text{body, wording.AsIs(ended.LastLine)}, "\n")
	}
	err := s.Send(ctx, core.Message{
		Title:       title,
		Body:        body,
		Category:    commandCategory,
		Key:         commandKey + input.IdempotencyKey,
		OnComputers: true,
		OnlyPushed:  true,
	})
	if errors.Is(err, errQueueFull) || errors.Is(err, errStopped) {
		return nil, huma.Error503ServiceUnavailable(err.Error())
	}
	return nil, err
}

func inShort(took time.Duration) wording.Text {
	hours, minutes, seconds := int(took.Hours()), int(took.Minutes())%60, int(took.Seconds())%60
	switch {
	case hours > 0:
		return wording.Say("%d h %d min", hours, minutes)
	case minutes > 0:
		return wording.Say("%d min %d s", minutes, seconds)
	default:
		return wording.Say("%d s", seconds)
	}
}
