package agent

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/node/github"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	wishesLimit   = 20
	wishLimit     = 4 << 10
	allWishLimit  = 24 << 10
	pushedToFirst = "origin/"
)

func (e *Executor) pullRequestWishes(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentPullWishesAsk
	if err := json.Unmarshal(body, &asked); err != nil || asked.Branch == "" {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the question for wishes is not valid")
	}
	answer, err := askOne(ctx, e, body, pullRequestsPatience, func(ctx context.Context, place onGitHub, number int64) (nodelink.AgentPullWishes, error) {
		wishes, through, err := place.program.Wishes(ctx, place.repository, number, asked.Since)
		if err != nil {
			return nodelink.AgentPullWishes{}, err
		}
		answer := nodelink.AgentPullWishes{Items: toWishes(wishes), Through: through}
		answer.Folder, answer.From = e.whereToRepair(ctx, place.top, asked)
		return answer, nil
	})
	if err != nil {
		met, err := e.metOnTheWay(err)
		return nodelink.AgentPullWishes{Obstacle: met, Through: asked.Since}, err
	}
	return answer, nil
}

func toWishes(found []github.Wish) []nodelink.AgentPullWish {
	var wishes []nodelink.AgentPullWish
	left := allWishLimit
	for _, one := range found[:min(len(found), wishesLimit)] {
		text := cutText(one.Body, min(wishLimit, max(left, 0)))
		left -= len(text)
		wishes = append(wishes, nodelink.AgentPullWish{Author: one.Author, Body: text, Path: cut(one.Path, pathLimit), Line: one.Line, URL: one.URL, At: one.At})
	}
	return wishes
}

func (e *Executor) whereToRepair(ctx context.Context, top string, asked nodelink.AgentPullWishesAsk) (folder, from string) {
	program, err := e.git(ctx)
	if err != nil {
		return "", ""
	}
	checkouts, err := program.Checkouts(ctx, top)
	if err != nil {
		e.logger.Warn("look for the folder of a pull request", "error", withoutPath(err))
	}
	branches, err := program.Branches(ctx, top)
	if err != nil {
		e.logger.Warn("look for the branch of a pull request", "error", withoutPath(err))
	}
	for _, name := range []string{pushedToFirst + asked.Branch, asked.Branch, pushedToFirst + asked.Base, asked.Base} {
		if from == "" && slices.ContainsFunc(branches, func(branch git.Branch) bool { return branch.Name == name }) {
			from = name
		}
	}
	checkouts = slices.DeleteFunc(checkouts, func(checkout git.Checkout) bool { return checkout.Gone || !isAllowed(e.allowed(), checkout.Path) })
	return checkedOutAt(checkouts, asked), from
}

func checkedOutAt(checkouts []git.Checkout, asked nodelink.AgentPullWishesAsk) string {
	for _, isIt := range []func(checkout git.Checkout) bool{
		func(checkout git.Checkout) bool { return checkout.Branch == asked.Branch },
		func(checkout git.Checkout) bool { return !checkout.Main && checkout.Commit == asked.Head },
	} {
		if index := slices.IndexFunc(checkouts, isIt); index >= 0 {
			return checkouts[index].Path
		}
	}
	return ""
}
