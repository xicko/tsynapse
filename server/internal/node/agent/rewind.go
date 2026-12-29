package agent

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	rewindPatience = 45 * time.Second
	leavePatience  = 5 * time.Second
	rewoundReason  = "its conversation goes back"

	rewoundPreface = "The owner took this conversation back to here. You may have worked on after this point, and you no longer know what you did then. " +
		"The files in this folder can still have changes from that time, and helpers, commands or workers that you started then can still run. " +
		"Read a file again before you rely on it."
)

var errBadRewind = nodelink.Errorf(nodelink.CodeInvalid, "the message to go back to is not valid")

type rewindWish struct {
	program      string
	folder       string
	conversation string
	messages     []string
}

func (w rewindWish) target() string {
	return w.messages[len(w.messages)-1]
}

func (w rewindWish) mark() string {
	return strings.Join([]string{w.conversation, w.messages[0], w.target(), strconv.Itoa(len(w.messages))}, " ")
}

type rewound struct {
	removed    int
	obstacle   string
	forgotGoal bool
}

type rewoundOnce struct {
	mark       string
	forgotGoal bool
}

func (r rewound) isDone(wanted rewindWish) bool {
	return r.obstacle == "" && r.removed == len(wanted.messages)
}

func (e *Executor) rewind(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentRewindAsk
	if err := json.Unmarshal(body, &asked); err != nil || !isRewindable(asked) {
		return nil, errBadRewind
	}
	if running := e.find(asked.SessionID); running != nil && running.isBusy() {
		return nodelink.AgentRewound{Obstacle: nodelink.ObstacleAtWork}, nil
	}
	provider, program, err := e.providerFor(ctx, asked.Provider)
	if err != nil {
		return nil, err
	}
	version, err := e.versions.of(ctx, program)
	if err != nil {
		return nil, errForkUnread
	}
	if !provider.rewindsWith(version) {
		return nodelink.AgentRewound{Obstacle: nodelink.RewindObstacleProgram}, nil
	}
	folder, err := e.openDirectory(asked.Directory)
	if err != nil {
		return nil, err
	}
	wanted := rewindWish{program: program, folder: folder, conversation: asked.Conversation, messages: asked.Messages}
	if asked.Do {
		return e.goBack(context.WithoutCancel(ctx), provider, asked, wanted)
	}
	obstacle, err := provider.reaches(ctx, wanted)
	if err != nil {
		return nil, e.unreadRewind(asked, err)
	}
	answer := nodelink.AgentRewound{Obstacle: obstacle}
	if obstacle == "" && asked.Files != nil {
		answer.Files, err = e.filesBefore(ctx, asked, comparePatience, nil)
	}
	return answer, err
}

func isRewindable(asked nodelink.AgentRewindAsk) bool {
	return isPlainID(asked.SessionID) && placePattern.MatchString(asked.Conversation) && len(asked.Messages) > 0 && len(asked.Messages) <= nodelink.MostRewoundMessages &&
		!slices.ContainsFunc(asked.Messages, func(message string) bool { return !isPlainID(message) }) && (asked.Files == nil || asked.Files.SessionID == asked.SessionID)
}

func (e *Executor) unreadRewind(asked nodelink.AgentRewindAsk, err error) error {
	e.logger.Warn("an agent did not take its conversation back", "session", asked.SessionID, "provider", asked.Provider, "error", withoutPath(err))
	return errForkUnread
}

func (e *Executor) goBack(ctx context.Context, provider provider, asked nodelink.AgentRewindAsk, wanted rewindWish) (nodelink.AgentRewound, error) {
	if e.isUntold(asked.SessionID) {
		return nodelink.AgentRewound{}, errUntold
	}
	if running := e.find(asked.SessionID); running != nil {
		err := running.leaveToRewind(ctx)
		if errors.Is(err, errOnlyAtRest) {
			return nodelink.AgentRewound{Obstacle: nodelink.ObstacleAtWork}, nil
		}
		if err != nil && !errors.Is(err, errNotRunning) {
			return nodelink.AgentRewound{}, err
		}
	}
	if asked.Files == nil {
		done, err := e.rewindOnce(ctx, provider, asked, wanted)
		return nodelink.AgentRewound{Obstacle: done.obstacle, Done: done.isDone(wanted), Removed: done.removed, ForgotGoal: done.forgotGoal}, err
	}
	var done rewound
	files, err := e.filesBefore(ctx, asked, returnPatience, func() (bool, error) {
		var err error
		done, err = e.rewindOnce(ctx, provider, asked, wanted)
		return done.isDone(wanted), err
	})
	return nodelink.AgentRewound{Obstacle: done.obstacle, Done: done.isDone(wanted), Removed: done.removed, Files: files, ForgotGoal: done.forgotGoal}, err
}

func (e *Executor) rewindOnce(ctx context.Context, provider provider, asked nodelink.AgentRewindAsk, wanted rewindWish) (rewound, error) {
	e.mutex.Lock()
	before := e.rewound[asked.SessionID]
	e.mutex.Unlock()
	if before.mark == wanted.mark() {
		return rewound{removed: len(wanted.messages), forgotGoal: before.forgotGoal}, nil
	}
	ctx, cancel := within(ctx, rewindPatience)
	defer cancel()
	obstacle, err := provider.reaches(ctx, wanted)
	if err != nil {
		return rewound{}, e.unreadRewind(asked, err)
	}
	if obstacle != "" {
		return rewound{obstacle: obstacle}, nil
	}
	done, err := provider.rewind(ctx, wanted)
	if err != nil && done.removed == 0 {
		return rewound{}, e.unreadRewind(asked, err)
	}
	if err != nil {
		e.logger.Warn("an agent took back only a part of its conversation", "session", asked.SessionID, "removed", done.removed, "wanted", len(wanted.messages), "error", withoutPath(err))
		done.obstacle = nodelink.ObstacleOnlyPart
	}
	if done.isDone(wanted) {
		e.mutex.Lock()
		e.rewound[asked.SessionID] = rewoundOnce{mark: wanted.mark(), forgotGoal: done.forgotGoal}
		e.mutex.Unlock()
		e.logger.Info("a conversation went back", "session", asked.SessionID, "provider", asked.Provider, "messages", done.removed)
	}
	return done, nil
}

func (s *session) leaveToRewind(ctx context.Context) error {
	s.taking.Lock()
	defer s.taking.Unlock()
	s.mutex.Lock()
	hasHelpers := len(s.helpers) > 0
	s.mutex.Unlock()
	if hasHelpers {
		return errOnlyAtRest
	}
	return s.leaveFor(ctx, rewoundReason)
}

func (e *Executor) filesBefore(ctx context.Context, asked nodelink.AgentRewindAsk, patience time.Duration, first func() (bool, error)) (*nodelink.AgentTakeBack, error) {
	return e.returnFiles(ctx, *asked.Files, patience, func(ctx context.Context, noted *notes) (nodelink.AgentTakeBack, error) {
		return noted.goBackBefore(ctx, asked.Messages[len(asked.Messages)-1], asked.Files.State, first)
	})
}

func (n *notes) goBackBefore(ctx context.Context, message, state string, first func() (bool, error)) (nodelink.AgentTakeBack, error) {
	begins := slices.IndexFunc(n.Turns, func(known turn) bool { return known.Message == message })
	if begins < 0 {
		return nodelink.AgentTakeBack{Obstacle: nodelink.ObstacleNoTurn}, nil
	}
	answer, plan, err := n.look(ctx, n.Turns[begins:])
	if err != nil || first == nil || state != answer.State {
		return answer, err
	}
	if isDone, err := first(); err != nil || !isDone {
		return answer, err
	}
	if plan.IsNothing() {
		return answer, nil
	}
	back := turn{TakesBack: n.Turns[begins].Number, TakesBackLast: n.Turns[len(n.Turns)-1].last(), Rewinds: true}
	switch err := n.putBack(ctx, plan, back); {
	case errors.Is(err, errKeepsMoving):
		answer.Obstacle = nodelink.ObstacleMoving
	case err != nil:
		answer.Obstacle = nodelink.ObstacleOnlyPart
	default:
		answer.Done = true
	}
	return answer, nil
}

func turnedBy(turns []turn) []git.Turned {
	turned := make([]git.Turned, 0, len(turns))
	for _, one := range turns {
		turned = append(turned, git.Turned{From: one.From, To: one.To})
	}
	return turned
}
