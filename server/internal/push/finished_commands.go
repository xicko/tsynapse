package push

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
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
	how, body := "is done", core.CallerName(ctx, s.dependencies.Devices, caller)+", "+inShort(time.Duration(ended.TookSeconds)*time.Second)
	if ended.ExitCode != 0 {
		how, body = "failed", fmt.Sprintf("%s, exit code %d", body, ended.ExitCode)
	}
	if ended.LastLine != "" {
		body += "\n" + ended.LastLine
	}
	err := s.Send(ctx, core.Message{
		Title:       shortened(ended.Command, shownOfCommand) + " " + how,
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

func inShort(took time.Duration) string {
	hours, minutes, seconds := int(took.Hours()), int(took.Minutes())%60, int(took.Seconds())%60
	switch {
	case hours > 0:
		return fmt.Sprintf("%d h %d min", hours, minutes)
	case minutes > 0:
		return fmt.Sprintf("%d min %d s", minutes, seconds)
	default:
		return fmt.Sprintf("%d s", seconds)
	}
}
