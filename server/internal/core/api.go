package core

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const problemPrefix = "urn:tsynapse:"

var ErrNotFound = errors.New("not found")

type PageInput struct {
	Limit  int    `query:"limit" minimum:"1" maximum:"100" default:"30" doc:"How many items to return"`
	Cursor string `query:"cursor" maxLength:"200" doc:"The nextCursor of the previous page"`
}

type Page[T any] struct {
	Items      []T    `json:"items" nullable:"false"`
	NextCursor string `json:"nextCursor,omitempty" doc:"Absent on the last page"`
}

type Output[T any] struct {
	Body T
}

type Created[T any] struct {
	Location string `header:"Location"`
	Body     T
}

type Empty struct{}

func Operation(id, method, path, tag, summary string, status int) huma.Operation {
	return huma.Operation{
		OperationID:                  id,
		Method:                       method,
		Path:                         path,
		Tags:                         []string{tag},
		Summary:                      summary,
		DefaultStatus:                status,
		RejectUnknownQueryParameters: true,
	}
}

const holdsSecrets = "secrets"

func WithSecrets(operation huma.Operation) huma.Operation {
	operation.Metadata = map[string]any{holdsSecrets: true}
	return operation
}

func HoldsSecrets(operation *huma.Operation) bool {
	return operation != nil && operation.Metadata[holdsSecrets] == true
}

func ServedUntil(day string, operation huma.Operation) huma.Operation {
	operation.Deprecated = true
	operation.Extensions = map[string]any{"x-sunset": day}
	return operation
}

func ProblemAt(status int, kind, detail, instance string) error {
	return &huma.ErrorModel{Type: ProblemType(kind), Status: status, Title: http.StatusText(status), Detail: detail, Instance: instance}
}

func Problem(status int, kind, detail string) error {
	return &huma.ErrorModel{Type: ProblemType(kind), Status: status, Title: http.StatusText(status), Detail: detail}
}

const (
	ThisComputer = "this computer"

	NeedsPhone   = "needs-phone"
	NoAccess     = "no-access"
	LoginRefused = "login-refused"
	AccessTaken  = "the access of this device was taken away. Another device can give it back"
)

func TooOld(computer, doWhat string) string {
	return fmt.Sprintf("tsynapse on %s is too old to %s. Update it under Devices.", computer, doWhat)
}

func ProblemType(kind string) string {
	return problemPrefix + kind
}

func HasProblem(err error, kind string) bool {
	var problem *huma.ErrorModel
	return errors.As(err, &problem) && problem.Type == ProblemType(kind)
}

func EncodeCursor(id uuid.UUID) string {
	return base64.RawURLEncoding.EncodeToString(id[:])
}

func DecodeCursor(cursor string) (uuid.UUID, error) {
	if cursor == "" {
		return uuid.Max, nil
	}
	decoded, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return uuid.UUID{}, huma.Error400BadRequest("the cursor is not valid")
	}
	id, err := uuid.FromBytes(decoded)
	if err != nil {
		return uuid.UUID{}, huma.Error400BadRequest("the cursor is not valid")
	}
	return id, nil
}

func ParseIDs(location string, texts []string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(texts))
	for index, text := range texts {
		id, err := uuid.Parse(text)
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("validation failed", &huma.ErrorDetail{
				Location: fmt.Sprintf("%s[%d]", location, index),
				Message:  "must be an id",
				Value:    text,
			})
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func NewPage[Row, Item any](rows []Row, limit int, convert func(Row) Item, id func(Row) uuid.UUID) Page[Item] {
	page := Page[Item]{Items: make([]Item, 0, min(len(rows), limit))}
	for index, row := range rows {
		if index == limit {
			page.NextCursor = EncodeCursor(id(rows[limit-1]))
			break
		}
		page.Items = append(page.Items, convert(row))
	}
	return page
}

func RequireSelf(ctx context.Context, deviceID string) (identity.Caller, error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return identity.Caller{}, huma.Error401Unauthorized("the caller is unknown")
	}
	if caller.DeviceID != deviceID {
		return identity.Caller{}, huma.Error403Forbidden("only the device itself may do this")
	}
	return caller, nil
}

func OutcomeOf(err error) Outcome {
	var told *nodelink.Error
	switch {
	case err == nil:
		return Succeeded
	case errors.As(err, &told), errors.Is(err, nodelink.ErrNeverSent):
		return Failed
	default:
		return Unanswered
	}
}

func NodeError(err error) error {
	var linkError *nodelink.Error
	switch {
	case err == nil:
		return nil
	case errors.Is(err, nodelink.ErrDisconnected):
		return huma.Error503ServiceUnavailable("tsynapse on the computer is not connected")
	case errors.Is(err, context.DeadlineExceeded):
		return huma.Error504GatewayTimeout("the computer did not answer in time")
	case errors.As(err, &linkError):
		return linkProblem(linkError)
	default:
		return fmt.Errorf("call the node: %w", err)
	}
}

func linkProblem(linkError *nodelink.Error) error {
	switch linkError.Code {
	case nodelink.CodeInvalid, nodelink.CodeUnfit:
		return huma.Error422UnprocessableEntity(linkError.Message)
	case nodelink.CodeNotFound:
		return huma.Error404NotFound(linkError.Message)
	case nodelink.CodeForbidden:
		return huma.Error403Forbidden(linkError.Message)
	case nodelink.CodeUnavailable, nodelink.CodeUnknownMethod:
		return huma.Error503ServiceUnavailable(linkError.Message)
	default:
		return huma.NewError(http.StatusBadGateway, linkError.Message)
	}
}
