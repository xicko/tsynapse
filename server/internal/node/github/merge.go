package github

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

type Method string

const (
	ByCommit Method = "MERGE"
	BySquash Method = "SQUASH"
	ByRebase Method = "REBASE"
)

const hasMoved = "409"

var ways = map[Method]string{ByCommit: "merge", BySquash: "squash", ByRebase: "rebase"}

type Hindrance string

const (
	Ended     Hindrance = "ended"
	Draft     Hindrance = "draft"
	Moved     Hindrance = "moved"
	Conflicts Hindrance = "conflicts"
	Behind    Hindrance = "behind"
	Blocked   Hindrance = "blocked"
	Queue     Hindrance = "queue"
	NoRight   Hindrance = "no_right"
	Unknown   Hindrance = "unknown"
	Refused   Hindrance = "refused"
)

type NotDoneError struct {
	Hindrance Hindrance
	Said      string
}

func (n *NotDoneError) Error() string {
	return "GitHub did not do it: " + string(n.Hindrance)
}

type rights struct {
	IsArchived       bool   `json:"isArchived"`
	IsPrivate        bool   `json:"isPrivate"`
	ViewerPermission string `json:"viewerPermission"`
	MergesBy         Method `json:"viewerDefaultMergeMethod"`
}

var (
	mayMerge = []string{"ADMIN", "MAINTAIN", "WRITE"}
	free     = []string{"CLEAN", "HAS_HOOKS", "UNSTABLE"}
	held     = map[string]Hindrance{"DIRTY": Conflicts, "BEHIND": Behind, "BLOCKED": Blocked}
)

func (n *wholeNode) hindrance(given rights) Hindrance {
	switch {
	case n.State != Open:
		return Ended
	case given.IsArchived || !slices.Contains(mayMerge, given.ViewerPermission):
		return NoRight
	case n.IsDraft:
		return Draft
	case n.IsMergeQueueEnabled:
		return Queue
	case slices.Contains(free, n.MergeStateStatus):
		return ""
	default:
		return cmp.Or(held[n.MergeStateStatus], Unknown)
	}
}

func (p Program) Merge(ctx context.Context, repository Repository, number int64, head string, by Method) error {
	now, err := p.Read(ctx, repository, number)
	switch {
	case err != nil:
		return err
	case now.Hindrance != "":
		return &NotDoneError{Hindrance: now.Hindrance}
	case now.Head != head:
		return &NotDoneError{Hindrance: Moved}
	}
	return notDone(p.write(ctx, http.MethodPut, pathOf(repository)+fmt.Sprintf("/pulls/%d/merge", number), map[string]string{"sha": head, "merge_method": ways[by]}))
}

func (p Program) Comment(ctx context.Context, repository Repository, number int64, text string) error {
	return notDone(p.write(ctx, http.MethodPost, pathOf(repository)+fmt.Sprintf("/issues/%d/comments", number), map[string]string{"body": text}))
}

func notDone(err error) error {
	refused, isRefused := errors.AsType[*refusal](err)
	switch {
	case !isRefused || refused.Status == badLogin || !strings.HasPrefix(refused.Status, "4"):
		return err
	case refused.Status == hasMoved:
		return &NotDoneError{Hindrance: Moved}
	default:
		return &NotDoneError{Hindrance: Refused, Said: refused.Message}
	}
}

func pathOf(repository Repository) string {
	return "repos/" + url.PathEscape(repository.Owner) + "/" + url.PathEscape(repository.Name)
}
