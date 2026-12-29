package agent

import (
	"context"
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
	err = visitCodex(ctx, visiting, nil, func(asked probe) error {
		resumed := map[string]any{"threadId": wanted.conversation, "excludeTurns": true}
		if err := asked.call(codexResumes, "thread/resume", resumed, &struct{}{}); err != nil {
			return fmt.Errorf("open the conversation: %w", err)
		}
		turnID, obstacle, err := asked.codexTurnOf(wanted)
		if err != nil || obstacle != "" {
			done.obstacle = obstacle
			return err
		}
		if err := asked.call(codexReverts, "thread/revert", map[string]any{"threadId": wanted.conversation, "beforeTurnId": turnID}, &struct{}{}); err != nil {
			return fmt.Errorf("take turns out of the conversation: %w", err)
		}
		done.removed = len(wanted.messages)
		return nil
	})
	return done, err
}

type codexListedTurn struct {
	ID    string            `json:"id"`
	Items []codexListedItem `json:"items"`
}

type codexListedItem struct {
	Type     string `json:"type"`
	ClientID string `json:"clientId"`
}

func (t codexListedTurn) beginsWith(message string) bool {
	first := slices.IndexFunc(t.Items, func(item codexListedItem) bool { return item.Type == "userMessage" })
	return first >= 0 && t.Items[first].ClientID == message
}

func (p probe) codexTurnOf(wanted rewindWish) (turnID, obstacle string, err error) {
	params := map[string]any{"threadId": wanted.conversation, "limit": codexTurnsAtOnce, "sortDirection": "desc"}
	for page := range codexPagesAtMost {
		var listed struct {
			Data []codexListedTurn `json:"data"`
			Next string            `json:"nextCursor"`
		}
		if err := p.call(codexFirstListing+page, "thread/turns/list", params, &listed); err != nil {
			return "", "", fmt.Errorf("list the turns of the conversation: %w", err)
		}
		for _, turn := range listed.Data {
			if turn.beginsWith(wanted.target()) {
				return turn.ID, "", nil
			}
		}
		if listed.Next == "" {
			break
		}
		params["cursor"] = listed.Next
	}
	return "", nodelink.RewindObstacleGone, nil
}
