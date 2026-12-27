package news

import (
	"context"
	"strconv"
	"time"

	"github.com/xicko/tsynapse/server/internal/wording"
)

const halfADay = 12 * time.Hour

type job struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Parameters struct {
		Message string `json:"message"`
	} `json:"parameters"`
	Healthy *bool `json:"healthy"`
	LastRun *struct {
		ID         string     `json:"id"`
		Status     string     `json:"status"`
		Message    string     `json:"message"`
		FinishedAt *time.Time `json:"finishedAt"`
	} `json:"lastRun"`
}

func (j job) mark() mark {
	made := mark{name: "job:" + j.ID}
	if j.LastRun != nil && j.LastRun.FinishedAt != nil {
		made.at = *j.LastRun.FinishedAt
	}
	return made
}

func aboutJob(item job) About {
	return About{Category: "jobs", JobID: item.ID}
}

func messageOf(finished job) string {
	switch {
	case finished.Kind == "reminder":
		return finished.Parameters.Message
	case finished.Kind == "day_count" && finished.LastRun.Status == "succeeded":
		return finished.LastRun.Message
	default:
		return ""
	}
}

func (r *reader) jobs() source {
	everyJob := list[job](r.hub, "/jobs", newestItems())
	return &feed[job]{
		list: func(ctx context.Context) (page[job], error) {
			listed, err := everyJob(ctx)
			var finished []job
			for _, item := range listed.Items {
				if item.LastRun != nil && item.LastRun.FinishedAt != nil {
					finished = append(finished, item)
				}
			}
			listed.Items = finished
			return listed, err
		},
		idOf: func(item job) string { return item.LastRun.ID },
		describe: func(_ context.Context, items []job) ([]piece, error) {
			var pieces []piece
			for _, item := range items {
				if body := messageOf(item); body != "" {
					pieces = append(pieces, piece{Message: Message{Title: item.Name, Body: body, About: aboutJob(item)}, mark: item.mark()})
				}
			}
			return pieces, nil
		},
		usefulFor: halfADay,
	}
}

func (r *reader) health() source {
	return &states[job]{
		list: list[job](r.hub, "/jobs", newestItems()),
		idOf: func(item job) string { return item.ID },
		standingOf: func(item job) standing {
			if item.Healthy == nil {
				return standing{}
			}
			return standing{State: strconv.FormatBool(*item.Healthy)}
		},
		describe: func(ctx context.Context, changed []job) ([]piece, error) {
			return each(changed, func(item job) piece {
				text := say(ctx, wording.Say("Not healthy"))
				if *item.Healthy {
					text = say(ctx, wording.Say("Healthy again"))
				}
				if item.LastRun != nil {
					text = join(": ", text, item.LastRun.Message)
				}
				return piece{Message: Message{Title: item.Name, Body: text, About: aboutJob(item)}, mark: item.mark(), urgent: true}
			}), nil
		},
		usefulFor: aWeek,
	}
}
