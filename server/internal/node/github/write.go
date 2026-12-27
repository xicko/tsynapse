package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

type refusal struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func (r *refusal) Error() string {
	return "GitHub refused with " + r.Status
}

func (r *refusal) Is(target error) bool {
	switch {
	case r.Status == badLogin:
		return target == ErrSignedOut
	case slices.Contains([]string{"403", "404"}, r.Status):
		return target == ErrNoAccess
	default:
		return target == ErrUnreachable
	}
}

func (p Program) write(ctx context.Context, method, address string, content any) error {
	body, err := json.Marshal(content)
	if err != nil {
		return fmt.Errorf("write to GitHub: %w", err)
	}
	output, err := p.run(asking(ctx, p.path, address, "--hostname", host, "--method", method, "--input", "-"), ctx.Err, bytes.NewReader(body))
	if err != nil {
		return err
	}
	return refusalIn(output)
}

func refusalIn(output []byte) error {
	var received refusal
	if err := json.Unmarshal(output, &received); err != nil {
		return errors.Join(ErrUnreachable, err)
	}
	if received.Status != "" {
		return &received
	}
	return nil
}
