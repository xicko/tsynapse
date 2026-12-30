package agent

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	codexWithRewind = "0.179.0"

	codexTurnsAtOnce  = 100
	codexPagesAtMost  = 50
	codexResumes      = 2
	codexReverts      = 3
	codexAsksGoal     = 4
	codexTurnsGoal    = 5
	codexFirstListing = 10
)

func (codex) rewindsWith(version string) bool {
	return compareVersions(version, codexWithRewind) >= 0
}

func (c *codexConversation) names(said prompt, params map[string]any) {
	if c.namesMessages && said.id != "" {
		params["clientUserMessageId"] = said.id
	}
}

func (codex) reaches(ctx context.Context, wanted rewindWish) (obstacle string, err error) {
	err = consultCodex(ctx, wanted.program, wanted.folder, func(asked probe) error {
		_, obstacle, err = asked.codexTurnOf(wanted)
		return err
	})
	if agentRefused(err) {
		return nodelink.RewindObstacleGone, nil
	}
	return obstacle, err
}

func (codex) rewind(ctx context.Context, wanted rewindWish) (done rewound, err error) {
	visiting := visit{program: wanted.program, folder: wanted.folder, patience: rewindPatience, leaves: leavePatience}
	goal := codexGoalBefore{conversation: wanted.conversation}
	err = visitCodex(ctx, visiting, nil, func(asked probe) error {
		turn, obstacle, err := asked.codexTurnOf(wanted)
		if err != nil || obstacle != "" {
			done.obstacle = obstacle
			return err
		}
		if err := goal.hold(asked, turn); err != nil {
			return err
		}
		resumed := map[string]any{"threadId": wanted.conversation, "excludeTurns": true, "config": asked.distrust.settings()}
		if err := asked.call(codexResumes, "thread/resume", resumed, &struct{}{}); err != nil {
			return fmt.Errorf("open the conversation: %w", err)
		}
		if err := asked.call(codexReverts, "thread/revert", map[string]any{"threadId": wanted.conversation, "beforeTurnId": turn.ID}, &struct{}{}); err != nil {
			return fmt.Errorf("take turns out of the conversation: %w", err)
		}
		done.removed = len(wanted.messages)
		err = goal.forget(asked)
		done.forgotGoal = goal.isForgotten
		return err
	})
	if goal.isHeld && !goal.isForgotten {
		visiting.patience = probeTimeout
		return done, errors.Join(err, visitCodex(ctx, visiting, nil, goal.release))
	}
	return done, err
}

type codexListedTurn struct {
	ID        string            `json:"id"`
	StartedAt int64             `json:"startedAt"`
	Items     []codexListedItem `json:"items"`
}

type codexListedItem struct {
	Type     string `json:"type"`
	ClientID string `json:"clientId"`
}

func (t codexListedTurn) beginsWith(message string) bool {
	first := slices.IndexFunc(t.Items, func(item codexListedItem) bool { return item.Type == "userMessage" })
	return first >= 0 && t.Items[first].ClientID == message
}

func (p probe) codexTurnOf(wanted rewindWish) (found codexListedTurn, obstacle string, err error) {
	params := map[string]any{"threadId": wanted.conversation, "limit": codexTurnsAtOnce, "sortDirection": "desc"}
	for page := range codexPagesAtMost {
		var listed struct {
			Data []codexListedTurn `json:"data"`
			Next string            `json:"nextCursor"`
		}
		if err := p.call(codexFirstListing+page, "thread/turns/list", params, &listed); err != nil {
			return found, "", fmt.Errorf("list the turns of the conversation: %w", err)
		}
		for _, turn := range listed.Data {
			if turn.beginsWith(wanted.target()) {
				return turn, "", nil
			}
		}
		if listed.Next == "" {
			break
		}
		params["cursor"] = listed.Next
	}
	return found, nodelink.RewindObstacleGone, nil
}

type codexGoalBefore struct {
	conversation string
	isYounger    bool
	isHeld       bool
	isForgotten  bool
}

func (g *codexGoalBefore) hold(asked probe, target codexListedTurn) error {
	var told struct {
		Goal *struct {
			codexGoal
			CreatedAt int64 `json:"createdAt"`
		} `json:"goal"`
	}
	err := asked.call(codexAsksGoal, "thread/goal/get", map[string]any{"threadId": g.conversation}, &told)
	switch {
	case agentRefused(err):
		return nil
	case err != nil:
		return fmt.Errorf("ask for the goal of the conversation: %w", err)
	case told.Goal == nil:
		return nil
	}
	g.isYounger = told.Goal.CreatedAt >= target.StartedAt
	if told.Goal.Status != goalActive {
		return nil
	}
	if err := asked.call(codexTurnsGoal, "thread/goal/set", g.wants(goalPaused), &struct{}{}); err != nil {
		return fmt.Errorf("hold the goal of the conversation: %w", err)
	}
	g.isHeld = true
	return nil
}

func (g *codexGoalBefore) wants(status string) map[string]any {
	return map[string]any{"threadId": g.conversation, "origin": "user", "status": status}
}

func (g *codexGoalBefore) forget(asked probe) error {
	if !g.isYounger {
		return nil
	}
	if err := asked.call(codexTurnsGoal, "thread/goal/clear", map[string]any{"threadId": g.conversation, "origin": "user"}, &struct{}{}); err != nil {
		return fmt.Errorf("remove the goal of the conversation: %w", err)
	}
	g.isForgotten = true
	return nil
}

func (g *codexGoalBefore) release(asked probe) error {
	if err := asked.call(codexTurnsGoal, "thread/goal/set", g.wants(goalActive), &struct{}{}); err != nil {
		return fmt.Errorf("go on with the goal of the conversation: %w", err)
	}
	return nil
}
