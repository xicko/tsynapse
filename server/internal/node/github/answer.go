package github

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

type State string

const (
	Open   State = "OPEN"
	Closed State = "CLOSED"
	Merged State = "MERGED"
)

type Review string

const (
	Approved       Review = "APPROVED"
	ChangesWanted  Review = "CHANGES_REQUESTED"
	ReviewRequired Review = "REVIEW_REQUIRED"
	Commented      Review = "COMMENTED"
	Dismissed      Review = "DISMISSED"
)

type Found struct {
	Main        string
	PullRequest *PullRequest
}

type PullRequest struct {
	Number    int64
	Title     string
	URL       string
	State     State
	Draft     bool
	Conflicts bool
	Review    Review
	Base      string
	Checks    Checks
}

type Checks struct {
	Passed  int64
	Failed  int64
	Running int64
}

const (
	badLogin    = "401"
	conflicting = "CONFLICTING"
)

var (
	refusals = []string{"NOT_FOUND", "FORBIDDEN"}

	passed = []string{"SUCCESS", "NEUTRAL", "SKIPPED", "COMPLETED"}
	failed = []string{"FAILURE", "ERROR", "CANCELLED", "TIMED_OUT", "ACTION_REQUIRED", "STARTUP_FAILURE"}
)

type answer[T any] struct {
	Status string `json:"status"`
	Errors []struct {
		Type string `json:"type"`
	} `json:"errors"`
	Data struct {
		Repository *T `json:"repository"`
	} `json:"data"`
}

type repositoryNode struct {
	Owner struct {
		Login string `json:"login"`
	} `json:"owner"`
	DefaultBranchRef struct {
		Name string `json:"name"`
	} `json:"defaultBranchRef"`
	PullRequests pullRequestList `json:"pullRequests"`
	Parent       struct {
		PullRequests pullRequestList `json:"pullRequests"`
	} `json:"parent"`
}

type pullRequestList struct {
	Nodes []pullRequestNode `json:"nodes"`
}

type pullRequestNode struct {
	Number              int64  `json:"number"`
	Title               string `json:"title"`
	URL                 string `json:"url"`
	State               State  `json:"state"`
	IsDraft             bool   `json:"isDraft"`
	ReviewDecision      Review `json:"reviewDecision"`
	Mergeable           string `json:"mergeable"`
	BaseRefName         string `json:"baseRefName"`
	HeadRepositoryOwner struct {
		Login string `json:"login"`
	} `json:"headRepositoryOwner"`
	Commits struct {
		Nodes []struct {
			Commit struct {
				StatusCheckRollup struct {
					Contexts countedChecks `json:"contexts"`
				} `json:"statusCheckRollup"`
			} `json:"commit"`
		} `json:"nodes"`
	} `json:"commits"`
}

type countedChecks struct {
	CheckRuns []stateCount `json:"checkRunCountsByState"`
	Statuses  []stateCount `json:"statusContextCountsByState"`
}

type stateCount struct {
	State string `json:"state"`
	Count int64  `json:"count"`
}

func read[T any](output []byte) (*T, error) {
	var received answer[T]
	if err := json.Unmarshal(output, &received); err != nil {
		return nil, errors.Join(ErrUnreachable, err)
	}
	repository := received.Data.Repository
	switch {
	case repository != nil:
		return repository, nil
	case received.Status == badLogin:
		return nil, ErrSignedOut
	}
	for _, reason := range received.Errors {
		if slices.Contains(refusals, reason.Type) {
			return nil, ErrNoAccess
		}
	}
	return nil, ErrUnreachable
}

func (r *repositoryNode) found() Found {
	own := slices.DeleteFunc(slices.Concat(r.PullRequests.Nodes, r.Parent.PullRequests.Nodes), func(node pullRequestNode) bool {
		return !strings.EqualFold(node.HeadRepositoryOwner.Login, r.Owner.Login)
	})
	found := Found{Main: r.DefaultBranchRef.Name}
	if len(own) == 0 {
		return found
	}
	chosen := max(slices.IndexFunc(own, func(node pullRequestNode) bool { return node.State == Open }), 0)
	found.PullRequest = own[chosen].shown()
	return found
}

func (n pullRequestNode) shown() *PullRequest {
	shown := &PullRequest{
		Number: n.Number, Title: n.Title, URL: n.URL, State: n.State, Draft: n.IsDraft,
		Conflicts: n.State == Open && n.Mergeable == conflicting, Review: n.ReviewDecision, Base: n.BaseRefName,
	}
	for _, node := range n.Commits.Nodes {
		shown.Checks = node.Commit.StatusCheckRollup.Contexts.counted()
	}
	return shown
}

func (c countedChecks) counted() Checks {
	var checks Checks
	for _, counted := range slices.Concat(c.CheckRuns, c.Statuses) {
		switch {
		case slices.Contains(passed, counted.State):
			checks.Passed += counted.Count
		case slices.Contains(failed, counted.State):
			checks.Failed += counted.Count
		default:
			checks.Running += counted.Count
		}
	}
	return checks
}
