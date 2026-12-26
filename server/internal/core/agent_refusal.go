package core

import (
	"errors"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/httperror"
)

type AgentRefusal string

func (r AgentRefusal) Error() string {
	return string(r)
}

func ToldToAgent(err error) error {
	var problem *huma.ErrorModel
	if !errors.As(err, &problem) || problem.Detail == "" {
		return err
	}
	return AgentRefusal(strings.TrimSuffix(httperror.BeginLarge(problem.Detail), ".") + ".")
}
