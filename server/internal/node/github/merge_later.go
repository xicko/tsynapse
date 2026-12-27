package github

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

const (
	mergeLater = `mutation ($input: EnablePullRequestAutoMergeInput!) { change: enablePullRequestAutoMerge(input: $input) { clientMutationId } }`
	mergeNever = `mutation ($input: DisablePullRequestAutoMergeInput!) { change: disablePullRequestAutoMerge(input: $input) { clientMutationId } }`
)

type changeVariables struct {
	Input any `json:"input"`
}

type laterInput struct {
	PullRequestID   string `json:"pullRequestId"`
	ExpectedHeadOID string `json:"expectedHeadOid"`
	MergeMethod     Method `json:"mergeMethod"`
}

type neverInput struct {
	PullRequestID string `json:"pullRequestId"`
}

func (p Program) MergeLater(ctx context.Context, repository Repository, number int64, head string, by Method) error {
	found, err := p.find(ctx, repository, number)
	if err != nil {
		return err
	}
	now := found.PullRequest
	switch held := now.hindrance(found.rights); {
	case held != Blocked && held != Behind:
		return &NotDoneError{Hindrance: cmp.Or(held, Unknown)}
	case now.HeadRefOid != head:
		return &NotDoneError{Hindrance: Moved}
	case !now.ViewerCanEnableAutoMerge:
		return &NotDoneError{Hindrance: Refused}
	}
	return p.change(ctx, mergeLater, laterInput{PullRequestID: now.ID, ExpectedHeadOID: head, MergeMethod: by})
}

func (p Program) MergeNever(ctx context.Context, repository Repository, number int64) error {
	found, err := p.find(ctx, repository, number)
	if err != nil {
		return err
	}
	if found.PullRequest.State != Open || found.PullRequest.AutoMergeRequest == nil {
		return nil
	}
	return p.change(ctx, mergeNever, neverInput{PullRequestID: found.PullRequest.ID})
}

func (p Program) change(ctx context.Context, question string, input any) error {
	body, err := json.Marshal(request{Query: question, Variables: changeVariables{Input: input}})
	if err != nil {
		return fmt.Errorf("write a change for GitHub: %w", err)
	}
	output, err := p.run(asking(ctx, p.path, "graphql", "--hostname", host, "--input", "-"), ctx.Err, bytes.NewReader(body))
	if err != nil {
		return err
	}
	var received struct {
		Status string `json:"status"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
		Data struct {
			Change *struct{} `json:"change"`
		} `json:"data"`
	}
	if err := json.Unmarshal(output, &received); err != nil {
		return errors.Join(ErrUnreachable, err)
	}
	switch {
	case received.Data.Change != nil:
		return nil
	case received.Status == badLogin:
		return ErrSignedOut
	case len(received.Errors) > 0:
		return &NotDoneError{Hindrance: Refused, Said: received.Errors[0].Message}
	default:
		return ErrUnreachable
	}
}
