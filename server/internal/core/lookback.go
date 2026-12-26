package core

import (
	"fmt"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

const mostSteps = 1440

type LookbackInput struct {
	Minutes int `query:"minutes" minimum:"1" maximum:"10080" default:"60" doc:"How far to look back"`
	Step    int `query:"step" minimum:"1" maximum:"60" default:"1" doc:"How many minutes one item stands for. An answer has at most 1440 items for each line, so a long time needs a longer step"`
}

func (i *LookbackInput) Resolve(huma.Context) []error {
	if i.Step > 0 && i.Minutes/i.Step > mostSteps {
		return []error{&huma.ErrorDetail{
			Location: "query.step", Value: i.Step,
			Message: fmt.Sprintf("%d minutes have more than %d steps of this length", i.Minutes, mostSteps),
		}}
	}
	return nil
}

func (i *LookbackInput) Until(now time.Time) (from, until time.Time) {
	until = now.UTC()
	return until.Add(-time.Duration(i.Minutes) * time.Minute), until
}

func (i *LookbackInput) StepLength() time.Duration {
	return time.Duration(i.Step) * time.Minute
}
