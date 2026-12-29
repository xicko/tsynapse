package agent

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	forkPreface = "This conversation is a copy of another one up to here. The other one goes on by itself, with every task, helper and command that it started. " +
		"The files are as they are now and not as they were at the end of the last answer, so read a file again before you rely on it."
	ownFolderPreface = "You work in a folder of your own now, which began with the files of the other conversation: "
	oldFolderPreface = ". Leave the folder that this conversation named so far alone."
)

var (
	placePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,199}$`)

	errSourceGone = nodelink.Errorf(nodelink.CodeNotFound, "the worktree of the session before was removed, so there are no files to continue with")
	errBadFork    = nodelink.Errorf(nodelink.CodeInvalid, "the answer to continue from is not valid")
	errForkUnread = nodelink.Errorf(nodelink.CodeUnavailable, "the agent did not say whether it still has the conversation, try again")
)

type forkAbility struct {
	newest  bool
	earlier bool
}

func (a forkAbility) offers() []string {
	var offers []string
	if a.newest {
		offers = append(offers, nodelink.AgentOffersFork)
	}
	if a.earlier {
		offers = append(offers, nodelink.AgentOffersForkEarlier)
	}
	return offers
}

func isForkable(fork nodelink.AgentFork) bool {
	return placePattern.MatchString(fork.Conversation) && (placePattern.MatchString(fork.At) || fork.At == "" && fork.Newest)
}

func (e *Executor) checkFork(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentForkCheck
	if err := json.Unmarshal(body, &asked); err != nil || !isForkable(asked.Fork) {
		return nil, errBadFork
	}
	provider, program, err := e.providerFor(ctx, asked.Provider)
	if err != nil {
		return nil, err
	}
	version, err := e.versions.of(ctx, program)
	if err != nil {
		return nil, errForkUnread
	}
	known, err := e.modelsOf(ctx, provider, program, version)
	switch {
	case err != nil && !known.forks.newest:
		return nil, errForkUnread
	case !known.forks.newest:
		return nodelink.AgentForkChecked{Obstacle: nodelink.ForkObstacleProgram}, nil
	case !asked.Fork.Newest && !known.forks.earlier:
		return nodelink.AgentForkChecked{Obstacle: nodelink.ForkObstacleNewest}, nil
	}
	if _, hasFiles := e.worktreeOf(asked.Fork.SessionID); asked.Worktree && !hasFiles {
		return nodelink.AgentForkChecked{Obstacle: nodelink.ForkObstacleRemoved}, nil
	}
	isThere, err := provider.remembers(ctx, program, asked.Fork.Conversation)
	if err != nil {
		e.logger.Warn("an agent did not say whether it has a conversation", "provider", asked.Provider, "error", withoutPath(err))
		return nil, errForkUnread
	}
	if !isThere {
		return nodelink.AgentForkChecked{Obstacle: nodelink.ForkObstacleGone}, nil
	}
	return nodelink.AgentForkChecked{}, nil
}

func (e *Executor) worktreeOf(sessionID string) (git.Worktree, bool) {
	known, found, err := e.worktrees.load(sessionID)
	if err != nil || !found || !known.Ready || known.Removed {
		return git.Worktree{}, false
	}
	_, err = allowedDirectory(e.allowed(), known.Path)
	return known.Worktree, err == nil
}

func (e *Executor) addWorktree(ctx context.Context, program git.Program, wish nodelink.AgentWorktreeWish, wanted git.Worktree) (git.Worktree, error) {
	if wish.Of == "" {
		return program.AddWorktree(ctx, e.worktrees.workFolder(), wish.From, wanted)
	}
	source, hasFiles := e.worktreeOf(wish.Of)
	if !hasFiles {
		return git.Worktree{}, errSourceGone
	}
	return program.CopyWorktree(ctx, e.worktrees.workFolder(), source.Path, wanted)
}

func prefaceFor(request nodelink.AgentStart, directory string) string {
	if request.Recap != "" {
		return request.Recap
	}
	if isCommand(request.Prompt) {
		return ""
	}
	if request.Rewound {
		return rewoundPreface
	}
	if request.Fork == nil {
		return ""
	}
	if request.Worktree == nil {
		return forkPreface
	}
	return forkPreface + " " + ownFolderPreface + directory + oldFolderPreface
}

func isCommand(text string) bool {
	return strings.HasPrefix(strings.TrimSpace(text), "/")
}

func (s *session) answered(place *nodelink.AgentAnswerPlace) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.place = place
}

func (s *session) tellPlace(event *nodelink.AgentEvent) {
	if event.Detail == "" && event.Tool == "" {
		event.Place = s.place
	}
	s.place = nil
}

func hasOption(help, option string) bool {
	return slices.Contains(strings.Fields(help), option)
}
