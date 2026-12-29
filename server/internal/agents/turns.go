package agents

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	turnsMax      = 50
	turnPromptMax = 200
)

var errNoTurns = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "show the changes of a single turn"))

type AgentTurnList struct {
	Obstacle string      `json:"obstacle,omitempty" enum:"no_git,no_repository,ignored,slow,not_begun,no_folder,unreadable" doc:"Why the turns are not known"`
	Since    *time.Time  `json:"since,omitempty" doc:"When the session began to follow its folder. The numbers of the turns start again when this changes."`
	Items    []AgentTurn `json:"items" nullable:"false" doc:"The last turns, oldest first"`
	Apart    bool        `json:"apart,omitempty" doc:"True when the session works in a linked worktree of Git and not in the main folder of a repository, so that its last turn can be taken back"`
}

type AgentTurn struct {
	Number  int64      `json:"number" doc:"Names the turn in the changes"`
	Last    int64      `json:"last" doc:"Higher than the number when several turns are kept as one"`
	Prompt  string     `json:"prompt" doc:"The beginning of the message that started the turn"`
	BeganAt time.Time  `json:"beganAt"`
	EndedAt *time.Time `json:"endedAt,omitempty" doc:"Missing while the turn goes on"`
	Files   int64      `json:"files" doc:"How many files the turn changed, known once it ended"`
	Added   int64      `json:"added"`
	Removed int64      `json:"removed"`

	TakesBack int64 `json:"takesBack,omitempty" doc:"The turn whose changes were taken back here. Missing for a turn of the agent"`

	TakesBackLast int64 `json:"takesBackLast,omitempty" doc:"The last of the turns whose changes were taken back here, when they were several"`
}

type SpanInput struct {
	Turn  int64 `query:"turn" minimum:"0" doc:"Only what this turn changed"`
	After int64 `query:"after" minimum:"0" doc:"Only what changed since this turn ended"`
}

func (i *SpanInput) Resolve(huma.Context) []error {
	if i.Turn > 0 && i.After > 0 {
		return []error{&huma.ErrorDetail{Location: "query.after", Message: "ask for one turn or for everything after one, not for both", Value: i.After}}
	}
	return nil
}

func (i *SpanInput) span() nodelink.AgentSpan {
	return nodelink.AgentSpan{Turn: i.Turn, After: i.After}
}

func cannotCompare(method string) error {
	switch method {
	case nodelink.MethodAgentTurns, nodelink.MethodAgentTurnChanges, nodelink.MethodAgentTurnDiff:
		return errNoTurns
	default:
		return errCannotCompare
	}
}

func (s *Service) listTurns(ctx context.Context, input *PathInput) (*PrivateOutput[AgentTurnList], error) {
	var found nodelink.AgentTurns
	err := s.askAboutChanges(ctx, input, func(sessionID string) (string, any) {
		return nodelink.MethodAgentTurns, nodelink.AgentTurnsAsk{SessionID: sessionID}
	}, &found)
	if err != nil {
		return nil, err
	}
	list := AgentTurnList{Obstacle: known(found.Obstacle, obstacles, nodelink.ObstacleUnreadable), Items: []AgentTurn{}, Apart: found.Apart}
	if !found.Since.IsZero() {
		list.Since = &found.Since
	}
	for _, turn := range found.Turns[max(0, len(found.Turns)-turnsMax):] {
		shown := AgentTurn{
			Number: turn.Number, Last: max(turn.Number, turn.Last), Prompt: shorten.To(turn.Prompt, turnPromptMax), BeganAt: turn.Began,
			Files: max(turn.Files, 0), Added: max(turn.Added, 0), Removed: max(turn.Removed, 0),
			TakesBack: max(turn.TakesBack, 0), TakesBackLast: max(turn.TakesBackLast, 0),
		}
		if !turn.Ended.IsZero() {
			shown.EndedAt = &turn.Ended
		}
		list.Items = append(list.Items, shown)
	}
	return &PrivateOutput[AgentTurnList]{CacheControl: privateAnswer, Body: list}, nil
}
