package nodelink

import (
	"encoding/json"
	"errors"
	"fmt"
)

type frameKind string

const (
	kindRequest  frameKind = "request"
	kindResponse frameKind = "response"
	kindData     frameKind = "data"
	kindCancel   frameKind = "cancel"
)

type frame struct {
	Kind   frameKind       `json:"kind"`
	ID     string          `json:"id"`
	Method string          `json:"method,omitempty"`
	Body   json.RawMessage `json:"body,omitempty"`
	Error  *Error          `json:"error,omitempty"`
}

type Code string

const (
	CodeUnknownMethod Code = "unknown_method"
	CodeInvalid       Code = "invalid"
	CodeNotFound      Code = "not_found"
	CodeForbidden     Code = "forbidden"
	CodeUnavailable   Code = "unavailable"
	CodeInternal      Code = "internal"
	CodeWouldResize   Code = "would_resize"
	CodeForgotten     Code = "forgotten"
	CodeUnfit         Code = "unfit"
	CodeTurnOver      Code = "turn_over"
)

type Error struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func Errorf(code Code, format string, arguments ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, arguments...)}
}

func HasCode(err error, code Code) bool {
	var linkError *Error
	return errors.As(err, &linkError) && linkError.Code == code
}

var (
	ErrDisconnected = errors.New("the computer is not connected")
	ErrNeverSent    = fmt.Errorf("%w", ErrDisconnected)
	ErrOverflow     = errors.New("the stream's reader fell behind")
)
