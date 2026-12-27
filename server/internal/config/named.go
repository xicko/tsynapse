package config

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/caarlos0/env/v11"
)

func named[Settings any](err error) error {
	found, isKnown := errors.AsType[env.AggregateError](err)
	if !isKnown {
		return err
	}
	problems := make([]error, 0, len(found.Errors))
	for _, problem := range found.Errors {
		if wrong, isWrong := errors.AsType[env.ParseError](problem); isWrong {
			problem = fmt.Errorf("%s: %w", variableOf(reflect.TypeFor[Settings](), wrong.Name), wrong.Err)
		}
		problems = append(problems, problem)
	}
	return errors.Join(problems...)
}

func variableOf(settings reflect.Type, fieldName string) string {
	field, _ := settings.FieldByName(fieldName)
	name, _, _ := strings.Cut(field.Tag.Get("env"), ",")
	return prefix + name
}
