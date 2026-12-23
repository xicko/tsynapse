package importer

import (
	"context"
	"fmt"
)

const (
	recordedBefore = "before"
	recordedNow    = "now"
)

type verdict struct {
	outcome string
	reason  string
	notes   []string
}

func skipped(reason string) verdict {
	return verdict{reason: reason}
}

func (r *run) remember(kind, id, when string) {
	if r.records[kind] == nil {
		r.records[kind] = map[string]string{}
	}
	r.records[kind][id] = when
}

func (r *run) take(ctx context.Context, section *Section, id string, decide func() (verdict, error)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	switch r.records[section.Kind][id] {
	case recordedBefore:
		section.Found++
		section.Before++
		return nil
	case recordedNow:
		section.Found++
		section.Present++
		return nil
	}
	decision, err := decide()
	if err != nil {
		return fmt.Errorf("import %s %s: %w", section.Kind, id, err)
	}
	section.Found++
	for _, note := range decision.notes {
		section.Notes = noted(section.Notes, note, id)
	}
	switch decision.outcome {
	case outcomeImported:
		section.Imported++
	case outcomePresent:
		section.Present++
	default:
		section.Skipped = noted(section.Skipped, decision.reason, id)
		return nil
	}
	r.remember(section.Kind, id, recordedNow)
	return nil
}

func takeEach[T any](
	ctx context.Context, r *run, section *Section, items []T, id func(T) string,
	decide func(ctx context.Context, item T) (verdict, error),
) error {
	for index, item := range items {
		if err := r.take(ctx, section, id(item), func() (verdict, error) { return decide(ctx, item) }); err != nil {
			return err
		}
		r.progress(section.Kind, index+1)
	}
	return nil
}

func (r *run) progress(kind string, done int) {
	if r.Options.Progress != nil {
		r.Options.Progress(kind, done)
	}
}
