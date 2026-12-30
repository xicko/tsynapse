package explorer

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	patience   = 20 * time.Second
	codePrefix = "explorer."
	kindPrefix = "explorer:"
)

var statuses = map[nodelink.Code]int{
	nodelink.CodeExplorerMissing:     http.StatusNotFound,
	nodelink.CodeExplorerExists:      http.StatusConflict,
	nodelink.CodeExplorerStale:       http.StatusConflict,
	nodelink.CodeExplorerDenied:      http.StatusForbidden,
	nodelink.CodeExplorerFull:        http.StatusInsufficientStorage,
	nodelink.CodeExplorerNotEmpty:    http.StatusConflict,
	nodelink.CodeExplorerBadName:     http.StatusUnprocessableEntity,
	nodelink.CodeExplorerTooLarge:    http.StatusRequestEntityTooLarge,
	nodelink.CodeExplorerGone:        http.StatusGone,
	nodelink.CodeExplorerBusy:        http.StatusConflict,
	nodelink.CodeExplorerLogin:       http.StatusBadGateway,
	nodelink.CodeExplorerChangedKey:  http.StatusBadGateway,
	nodelink.CodeExplorerUnreachable: http.StatusGatewayTimeout,
	nodelink.CodeExplorerUnsupported: http.StatusUnprocessableEntity,
	nodelink.CodeExplorerFailed:      http.StatusBadGateway,
	nodelink.CodeExplorerReading:     http.StatusConflict,
	nodelink.CodeExplorerLocked:      http.StatusUnprocessableEntity,
	nodelink.CodeExplorerDamaged:     http.StatusUnprocessableEntity,
}

var errNotShown = nodelink.Errorf(nodelink.CodeUnavailable, "the hub cannot show the files of this computer. Update tsynapse there, turn on “Show all files” there, and allow it under Devices")

var errOlderNode = core.Problem(http.StatusConflict, kindPrefix+"older-node", core.TooOld(core.ThisComputer, "show its files this way"))

func problemOf(err error) error {
	var told *nodelink.Error
	if !errors.As(err, &told) {
		return core.NodeError(err)
	}
	if told.Code == nodelink.CodeUnknownMethod {
		return errOlderNode
	}
	status, isOurs := statuses[told.Code]
	if !isOurs {
		return core.NodeError(err)
	}
	return core.Problem(status, kindOf(told.Code), told.Message)
}

func kindOf(code nodelink.Code) string {
	return kindPrefix + shortCode(code)
}

func shortCode(code nodelink.Code) string {
	return strings.ReplaceAll(strings.TrimPrefix(string(code), codePrefix), "_", "-")
}

func badName(location, expected string) error {
	return &huma.ErrorModel{
		Type:   core.ProblemType(kindOf(nodelink.CodeExplorerBadName)),
		Status: http.StatusUnprocessableEntity,
		Title:  http.StatusText(http.StatusUnprocessableEntity),
		Detail: "This name does not work there",
		Errors: []*huma.ErrorDetail{{Location: location, Message: expected}},
	}
}
