package github

import (
	"cmp"
	"context"
	_ "embed"
	"errors"
	"slices"
	"strings"
	"time"
)

//go:embed pull_request.graphql
var pullRequestQuestion string

var ErrNoPullRequest = errors.New("the repository has no such pull request")

type Outcome string

const (
	Passed  Outcome = "passed"
	Failed  Outcome = "failed"
	Running Outcome = "running"
	Skipped Outcome = "skipped"
)

type Whole struct {
	OpenPullRequest

	Head    string
	IsFork  bool
	Files   int64
	Body    string
	Runs    []CheckRun
	Commits []Commit
	Remarks []Remark

	CommitsInAll int64
	RemarksInAll int64

	IsPublic  bool
	MergesBy  Method
	Hindrance Hindrance

	MayMergeLater   bool
	MergesLater     bool
	AskedReviews    int64
	ChangesWanted   int64
	OpenDiscussions int64
}

type CheckRun struct {
	Name    string
	Outcome Outcome
	URL     string
}

type Commit struct {
	ID     string
	Title  string
	Author string
	At     time.Time
}

type Remark struct {
	Author string
	Review Review
	Body   string
	Lines  int64
	URL    string
	At     time.Time
}

type numberVariables struct {
	Owner  string `json:"owner"`
	Name   string `json:"name"`
	Number int64  `json:"number"`
}

type actor struct {
	Login string `json:"login"`
}

type wholeNode struct {
	openNode

	HeadRefOid        string          `json:"headRefOid"`
	IsCrossRepository bool            `json:"isCrossRepository"`
	ChangedFiles      int64           `json:"changedFiles"`
	Body              string          `json:"body"`
	Commits           listed[commit]  `json:"commits"`
	Head              listed[headRun] `json:"head"`
	Comments          listed[comment] `json:"comments"`
	Reviews           listed[review]  `json:"reviews"`

	MergeStateStatus    string `json:"mergeStateStatus"`
	IsMergeQueueEnabled bool   `json:"isMergeQueueEnabled"`

	ID                       string         `json:"id"`
	ViewerCanEnableAutoMerge bool           `json:"viewerCanEnableAutoMerge"`
	AutoMergeRequest         *struct{}      `json:"autoMergeRequest"`
	ReviewRequests           listed[any]    `json:"reviewRequests"`
	LatestVerdicts           listed[review] `json:"latestOpinionatedReviews"`
	ReviewThreads            listed[thread] `json:"reviewThreads"`
}

type thread struct {
	IsResolved bool `json:"isResolved"`
}

type listed[T any] struct {
	TotalCount int64 `json:"totalCount"`
	Nodes      []T   `json:"nodes"`
}

type commit struct {
	Commit struct {
		AbbreviatedOid  string    `json:"abbreviatedOid"`
		MessageHeadline string    `json:"messageHeadline"`
		CommittedDate   time.Time `json:"committedDate"`
		Author          struct {
			Name string `json:"name"`
			User actor  `json:"user"`
		} `json:"author"`
	} `json:"commit"`
}

type headRun struct {
	Commit struct {
		StatusCheckRollup struct {
			Contexts struct {
				countedChecks

				Nodes []run `json:"nodes"`
			} `json:"contexts"`
		} `json:"statusCheckRollup"`
	} `json:"commit"`
}

type run struct {
	Name       string `json:"name"`
	Conclusion string `json:"conclusion"`
	Status     string `json:"status"`
	DetailsURL string `json:"detailsUrl"`
	CheckSuite struct {
		WorkflowRun struct {
			Workflow struct {
				Name string `json:"name"`
			} `json:"workflow"`
		} `json:"workflowRun"`
	} `json:"checkSuite"`

	Context   string `json:"context"`
	State     string `json:"state"`
	TargetURL string `json:"targetUrl"`
}

type comment struct {
	Author    actor     `json:"author"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
	URL       string    `json:"url"`
}

type review struct {
	Author      actor     `json:"author"`
	Body        string    `json:"body"`
	State       Review    `json:"state"`
	SubmittedAt time.Time `json:"submittedAt"`
	URL         string    `json:"url"`
	Comments    struct {
		TotalCount int64 `json:"totalCount"`
	} `json:"comments"`
}

type foundRepository struct {
	rights

	PullRequest *wholeNode `json:"pullRequest"`
}

func (p Program) Read(ctx context.Context, repository Repository, number int64) (Whole, error) {
	found, err := p.find(ctx, repository, number)
	if err != nil {
		return Whole{}, err
	}
	whole := found.PullRequest.whole()
	whole.IsPublic, whole.MergesBy = !found.IsPrivate, found.MergesBy
	whole.Hindrance = found.PullRequest.hindrance(found.rights)
	return whole, nil
}

func (p Program) find(ctx context.Context, repository Repository, number int64) (*foundRepository, error) {
	found, err := ask[foundRepository](ctx, p, pullRequestQuestion, numberVariables{Owner: repository.Owner, Name: repository.Name, Number: number})
	if err != nil {
		return nil, err
	}
	if found.PullRequest == nil {
		return nil, ErrNoPullRequest
	}
	return found, nil
}

func (n *wholeNode) whole() Whole {
	whole := Whole{
		OpenPullRequest: n.open(), Head: n.HeadRefOid, IsFork: n.IsCrossRepository, Files: n.ChangedFiles, Body: n.Body,
		CommitsInAll: n.Commits.TotalCount, RemarksInAll: n.Comments.TotalCount + n.Reviews.TotalCount,

		MayMergeLater: n.ViewerCanEnableAutoMerge, MergesLater: n.AutoMergeRequest != nil, AskedReviews: n.ReviewRequests.TotalCount,
	}
	for _, one := range n.LatestVerdicts.Nodes {
		if one.State == ChangesWanted {
			whole.ChangesWanted++
		}
	}
	for _, one := range n.ReviewThreads.Nodes {
		if !one.IsResolved {
			whole.OpenDiscussions++
		}
	}
	for _, head := range n.Head.Nodes {
		contexts := head.Commit.StatusCheckRollup.Contexts
		whole.Checks = contexts.counted()
		for _, one := range contexts.Nodes {
			whole.Runs = append(whole.Runs, one.shown())
		}
	}
	for _, one := range n.Commits.Nodes {
		made := one.Commit
		whole.Commits = append(whole.Commits, Commit{
			ID: made.AbbreviatedOid, Title: made.MessageHeadline, Author: cmp.Or(made.Author.User.Login, made.Author.Name), At: made.CommittedDate,
		})
	}
	for _, one := range n.Comments.Nodes {
		whole.Remarks = append(whole.Remarks, Remark{Author: one.Author.Login, Body: one.Body, URL: one.URL, At: one.CreatedAt})
	}
	for _, one := range n.Reviews.Nodes {
		if one.SubmittedAt.IsZero() {
			continue
		}
		whole.Remarks = append(whole.Remarks, Remark{
			Author: one.Author.Login, Review: one.State, Body: one.Body, Lines: one.Comments.TotalCount, URL: one.URL, At: one.SubmittedAt,
		})
	}
	slices.SortStableFunc(whole.Remarks, func(one, other Remark) int { return one.At.Compare(other.At) })
	return whole
}

func (r run) shown() CheckRun {
	if r.Context != "" {
		return CheckRun{Name: r.Context, Outcome: outcomeOf(r.State), URL: r.TargetURL}
	}
	name := r.Name
	if workflow := r.CheckSuite.WorkflowRun.Workflow.Name; workflow != "" && !strings.Contains(name, workflow) {
		name = workflow + " / " + name
	}
	return CheckRun{Name: name, Outcome: outcomeOf(cmp.Or(r.Conclusion, r.Status)), URL: r.DetailsURL}
}

func outcomeOf(state string) Outcome {
	switch {
	case state == "SKIPPED" || state == "NEUTRAL":
		return Skipped
	case slices.Contains(passed, state):
		return Passed
	case slices.Contains(failed, state):
		return Failed
	default:
		return Running
	}
}
