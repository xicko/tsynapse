package core

import (
	"context"
	"errors"

	"github.com/xicko/tsynapse/server/internal/wording"
)

var ErrTooEarly = errors.New("it is too early to say")

type Finding struct {
	Subject  string
	DeviceID string
	Level    int32
	Keeps    int32
	Sure     bool
	Urgent   bool
	Title    wording.Text
	Detail   wording.Text
	Action   wording.Text
	Over     wording.Text
}

type ProblemTexts struct {
	Title  wording.Text `json:"title"`
	Detail wording.Text `json:"detail"`
	Action wording.Text `json:"action"`
	Over   wording.Text `json:"over"`
}

type Check struct {
	Kind          string
	Label         wording.Text
	Once          bool
	AgainEachTime bool
	OnlyElsewhere bool
	Look          func(ctx context.Context) ([]Finding, error)
	Settle        func(ctx context.Context) error
}
