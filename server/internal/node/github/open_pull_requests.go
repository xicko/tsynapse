package github

import (
	"context"
	_ "embed"
	"time"
)

//go:embed open_pull_requests.graphql
var openQuestion string

type OpenPullRequest struct {
	PullRequest

	Branch    string
	Author    string
	ChangedAt time.Time
	Added     int64
	Removed   int64
}

type OpenPullRequests struct {
	Total int64
	Items []OpenPullRequest
	Next  string
}

type openVariables struct {
	Owner string  `json:"owner"`
	Name  string  `json:"name"`
	First int     `json:"first"`
	After *string `json:"after"`
}

type openNode struct {
	pullRequestNode

	HeadRefName string    `json:"headRefName"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Additions   int64     `json:"additions"`
	Deletions   int64     `json:"deletions"`
	Author      struct {
		Login string `json:"login"`
	} `json:"author"`
}

type openRepository struct {
	PullRequests struct {
		TotalCount int64 `json:"totalCount"`
		PageInfo   struct {
			HasNextPage bool   `json:"hasNextPage"`
			EndCursor   string `json:"endCursor"`
		} `json:"pageInfo"`
		Nodes []openNode `json:"nodes"`
	} `json:"pullRequests"`
}

func (p Program) Open(ctx context.Context, repository Repository, first int, after string) (OpenPullRequests, error) {
	variables := openVariables{Owner: repository.Owner, Name: repository.Name, First: first}
	if after != "" {
		variables.After = &after
	}
	answer, err := ask[openRepository](ctx, p, openQuestion, variables)
	if err != nil {
		return OpenPullRequests{}, err
	}
	listed := answer.PullRequests
	found := OpenPullRequests{Total: listed.TotalCount}
	if listed.PageInfo.HasNextPage {
		found.Next = listed.PageInfo.EndCursor
	}
	for _, node := range listed.Nodes {
		found.Items = append(found.Items, OpenPullRequest{
			PullRequest: *node.shown(), Branch: node.HeadRefName, Author: node.Author.Login,
			ChangedAt: node.UpdatedAt, Added: node.Additions, Removed: node.Deletions,
		})
	}
	return found, nil
}
