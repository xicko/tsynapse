package core

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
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
	first, width := utf8.DecodeRuneInString(problem.Detail)
	return AgentRefusal(string(unicode.ToUpper(first)) + strings.TrimSuffix(problem.Detail[width:], ".") + ".")
}
