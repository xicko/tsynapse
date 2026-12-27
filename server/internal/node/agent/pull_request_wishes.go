package agent

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/node/github"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	wishesLimit   = 20
	wishLimit     = 4 << 10
	shortestWish  = 400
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
		fitting := thatFit(wishes)
		answer := nodelink.AgentPullWishes{Items: toWishes(wishes[:fitting]), Through: through, More: fitting < len(wishes)}
		if answer.More {
			answer.Through = wishes[fitting-1].At
		}
		answer.Folder, answer.From = e.whereToRepair(ctx, place.top, asked)
		return answer, nil
	})
	if err != nil {
		met, err := e.metOnTheWay(err)
		return nodelink.AgentPullWishes{Obstacle: met, Through: asked.Since}, err
	}
	return answer, nil
}

func thatFit(found []github.Wish) int {
	fitting, letters := 0, 0
	for fitting < len(found) {
		end, more := fitting, 0
		for end < len(found) && found[end].At.Equal(found[fitting].At) {
			more += min(len(found[end].Body), wishLimit)
			end++
		}
		if fitting > 0 && (end > wishesLimit || letters+more > allWishLimit) {
			break
		}
		fitting, letters = end, letters+more
	}
	return fitting
}

func toWishes(found []github.Wish) []nodelink.AgentPullWish {
	letters := 0
	for _, one := range found {
		letters += min(len(one.Body), wishLimit)
	}
	longest := wishLimit
	if letters > allWishLimit {
		longest = max(allWishLimit/len(found), shortestWish)
	}
	var wishes []nodelink.AgentPullWish
	for _, one := range found {
		whole := cutText(one.Body, len(one.Body))
		text := cutText(whole, longest)
		wishes = append(wishes, nodelink.AgentPullWish{Author: one.Author, Body: text, Path: shorten.Bytes(one.Path, pathLimit), Line: one.Line, URL: one.URL, Cut: text != whole, At: one.At})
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
