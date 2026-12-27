package github

import (
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

//go:embed talk.graphql
var talkQuestion string

const (
	person   = "User"
	notFound = "404"
)

var mayPush = []string{"admin", "write"}

type Wish struct {
	Author string
	Body   string
	Path   string
	Line   int64
	URL    string
	At     time.Time
}

type said struct {
	Author struct {
		Kind  string `json:"__typename"`
		Login string `json:"login"`
	} `json:"author"`
	Body      string    `json:"body"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"createdAt"`
}

type saidInReview struct {
	said

	State       Review    `json:"state"`
	SubmittedAt time.Time `json:"submittedAt"`
}

type saidOnLine struct {
	said

	Review struct {
		SubmittedAt time.Time `json:"submittedAt"`
	} `json:"pullRequestReview"`
}

type talk struct {
	PullRequest *struct {
		Comments listed[said]         `json:"comments"`
		Reviews  listed[saidInReview] `json:"reviews"`
		Threads  listed[struct {
			IsResolved bool               `json:"isResolved"`
			Path       string             `json:"path"`
			Line       int64              `json:"line"`
			Comments   listed[saidOnLine] `json:"comments"`
		}] `json:"reviewThreads"`
	} `json:"pullRequest"`
}

func (p Program) Wishes(ctx context.Context, repository Repository, number int64, since time.Time) (wishes []Wish, through time.Time, err error) {
	found, err := ask[talk](ctx, p, talkQuestion, numberVariables{Owner: repository.Owner, Name: repository.Name, Number: number})
	if err != nil {
		return nil, since, err
	}
	if found.PullRequest == nil {
		return nil, since, ErrNoPullRequest
	}
	asked := slices.DeleteFunc(found.wishes(), func(one wishOf) bool { return !one.At.After(since) })
	through = since
	trusted := map[string]bool{}
	for _, one := range asked {
		through = later(through, one.At)
		if one.kind != person || strings.TrimSpace(one.Body) == "" {
			continue
		}
		mayWrite, isKnown := trusted[one.Author]
		if !isKnown {
			if mayWrite, err = p.mayWrite(ctx, repository, one.Author); err != nil {
				return nil, since, err
			}
			trusted[one.Author] = mayWrite
		}
		if mayWrite {
			wishes = append(wishes, one.Wish)
		}
	}
	slices.SortStableFunc(wishes, func(one, other Wish) int { return one.At.Compare(other.At) })
	return wishes, through, nil
}

type wishOf struct {
	Wish

	kind string
}

func (s said) wish(at time.Time) wishOf {
	return wishOf{kind: s.Author.Kind, Wish: Wish{Author: s.Author.Login, Body: s.Body, URL: s.URL, At: at}}
}

func (t *talk) wishes() []wishOf {
	var wishes []wishOf
	for _, one := range t.PullRequest.Comments.Nodes {
		wishes = append(wishes, one.wish(one.CreatedAt))
	}
	for _, one := range t.PullRequest.Reviews.Nodes {
		if one.State == ChangesWanted || one.State == Commented {
			wishes = append(wishes, one.wish(one.SubmittedAt))
		}
	}
	for _, thread := range t.PullRequest.Threads.Nodes {
		if thread.IsResolved {
			continue
		}
		for _, one := range thread.Comments.Nodes {
			if one.Review.SubmittedAt.IsZero() {
				continue
			}
			wish := one.wish(later(one.CreatedAt, one.Review.SubmittedAt))
			wish.Path, wish.Line = thread.Path, thread.Line
			wishes = append(wishes, wish)
		}
	}
	return wishes
}

func later(one, other time.Time) time.Time {
	if one.After(other) {
		return one
	}
	return other
}

func (p Program) mayWrite(ctx context.Context, repository Repository, login string) (bool, error) {
	address := pathOf(repository) + "/collaborators/" + url.PathEscape(login) + "/permission"
	output, err := p.run(asking(ctx, p.path, address, "--hostname", host, "--method", http.MethodGet), ctx.Err, strings.NewReader(""))
	if err != nil {
		return false, err
	}
	var received struct {
		Permission string `json:"permission"`
	}
	if err := json.Unmarshal(output, &received); err != nil {
		return false, errors.Join(ErrUnreachable, err)
	}
	if received.Permission != "" {
		return slices.Contains(mayPush, received.Permission), nil
	}
	refused := cmp.Or(refusalIn(output), ErrUnreachable)
	if answer, isAnswer := errors.AsType[*refusal](refused); isAnswer && answer.Status == notFound {
		return false, nil
	}
	return false, fmt.Errorf("find out who may write to the repository: %w", refused)
}
