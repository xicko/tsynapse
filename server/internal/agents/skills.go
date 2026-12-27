package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	skillsAction   = "agent.skills"
	takesSkills    = "codex"
	mostSkills     = 500
	skillListShare = 50

	leftOutUnreadable = "unreadable"
	leftOutName       = "name"
)

var (
	skillObstacles = []string{nodelink.SkillsWithoutCodex, nodelink.SkillsNeedNewerCodex, nodelink.SkillsCannotBeRead}
	skillReasons   = []string{leftOutUnreadable, leftOutName, "no_description", "owner_only", "nested", "taken"}

	errNoSkills      = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "give your skills to Codex"))
	errTooManySkills = huma.Error409Conflict(fmt.Sprintf("At most %d skills of a computer can be off", nodelink.MostSkillsTurnedOff))
	errBadSkill      = huma.Error422UnprocessableEntity("the name of a skill is not valid")
)

type AgentSkillsInput struct {
	NodeID string `query:"nodeId" required:"true" minLength:"1" maxLength:"64"`
}

type AgentSkill struct {
	ID        string `json:"id" doc:"The name of its folder"`
	Name      string `json:"name"`
	About     string `json:"about,omitempty" doc:"What the skill says about itself, as plain text"`
	SizeBytes int64  `json:"sizeBytes"`
	Partial   bool   `json:"partial,omitempty" doc:"The folder holds more than the computer looked at, so it is larger"`
	Scripts   bool   `json:"scripts" doc:"It holds files that can run"`
	Hooks     bool   `json:"hooks" doc:"It names hooks, which only Claude Code runs"`
	Enabled   bool   `json:"enabled" doc:"The next session gets it"`
	LeftOut   string `json:"leftOut,omitempty" enum:"unreadable,name,no_description,owner_only,nested,taken" doc:"Why no session gets it, whatever the owner chose: its file or its name cannot be used, it says nothing about itself, only the owner may call it, it holds more skills inside, or another skill has this name"`
	Tokens    int64  `json:"tokens" doc:"About how much room it takes in the list of skills that the agent reads"`
}

type AgentSkillList struct {
	Items    []AgentSkill `json:"items" nullable:"false"`
	Obstacle string       `json:"obstacle,omitempty" enum:"no_codex,old_codex,unreadable" doc:"Why there is nothing to choose: the computer has no Codex, its Codex takes no skills from others, or the folder cannot be read"`
	Complete bool         `json:"complete" doc:"False when the computer has more skills than it could look at"`
	Room     int64        `json:"room,omitempty" doc:"About how many tokens Codex keeps for its list of skills, which is 2 percent of the conversation size that its last session told. Missing before the first one"`
}

type ChooseAgentSkillsInput struct {
	AgentSkillsInput
	Body struct {
		Enabled map[string]bool `json:"enabled" minProperties:"1" maxProperties:"500" doc:"Changes only the skills that it names, by their id. It counts from the next start of an agent"`
	}
}

func (s *Service) registerSkills(api huma.API) {
	huma.Register(api, core.Operation("list-agent-skills", http.MethodGet, "/agent-skills", tag, "List the skills of the owner on a node, which its Codex sessions get", http.StatusOK), s.listSkills)
	huma.Register(api, core.Operation("choose-agent-skills", http.MethodPatch, "/agent-skills", tag, "Choose which skills of a node its next Codex sessions get", http.StatusNoContent), s.chooseSkills)
}

func (s *Service) skillsOff(ctx context.Context, nodeID string) ([]string, error) {
	off, err := s.queries.ListAgentSkillsOff(ctx, store.ListAgentSkillsOffParams{NodeID: nodeID, RowLimit: nodelink.MostSkillsTurnedOff})
	if err != nil {
		return nil, fmt.Errorf("list the skills that are off: %w", err)
	}
	return off, nil
}

func (s *Service) listSkills(ctx context.Context, input *AgentSkillsInput) (*PrivateOutput[AgentSkillList], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	off, err := s.skillsOff(ctx, input.NodeID)
	if err != nil {
		return nil, err
	}
	var found nodelink.AgentSkills
	err = s.call(ctx, listTimeout, input.NodeID, nodelink.MethodAgentSkills, nodelink.AgentSkillsWanted{Off: off}, &found)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, errNoSkills
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	room, err := s.queries.GetLastAgentRoom(ctx, store.GetLastAgentRoomParams{Provider: takesSkills, NodeID: input.NodeID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("read how large a conversation is: %w", err)
	}
	list := AgentSkillList{
		Items: []AgentSkill{}, Obstacle: known(found.Obstacle, skillObstacles, nodelink.SkillsCannotBeRead),
		Complete: found.Complete && len(found.Skills) <= mostSkills, Room: room / skillListShare,
	}
	for _, skill := range found.Skills[:min(len(found.Skills), mostSkills)] {
		list.Items = append(list.Items, toSkill(skill))
	}
	return &PrivateOutput[AgentSkillList]{CacheControl: privateAnswer, Body: list}, nil
}

func toSkill(told nodelink.AgentSkill) AgentSkill {
	leftOut := known(told.LeftOut, skillReasons, leftOutUnreadable)
	if leftOut == "" && !isSkillID(told.ID) {
		leftOut = leftOutName
	}
	return AgentSkill{
		ID:        storable(told.ID),
		Name:      shorten.Line(told.Name, nodelink.LongestSkillShownName),
		About:     shorten.Line(told.About, nodelink.LongestSkillAbout),
		SizeBytes: max(told.Bytes, 0),
		Partial:   told.IsPartial,
		Scripts:   told.Scripts,
		Hooks:     told.Hooks,
		Enabled:   told.On && leftOut == "",
		LeftOut:   leftOut,
		Tokens:    max(told.Tokens, 0),
	}
}

func isSkillID(id string) bool {
	return id != "" && !strings.HasPrefix(id, ".") && utf8.ValidString(id) && utf8.RuneCountInString(id) <= nodelink.LongestSkillID &&
		!strings.ContainsAny(id, `/\`) && !strings.ContainsFunc(id, func(character rune) bool { return !unicode.IsPrint(character) })
}

func (s *Service) chooseSkills(ctx context.Context, input *ChooseAgentSkillsInput) (*core.Empty, error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	var on, off []string
	for id, isEnabled := range input.Body.Enabled {
		switch {
		case !isSkillID(id):
			return nil, errBadSkill
		case isEnabled:
			on = append(on, id)
		default:
			off = append(off, id)
		}
	}
	err := s.saveSkills(ctx, input.NodeID, on, off)
	outcome := core.Succeeded
	if err != nil {
		outcome = core.Failed
	}
	s.record(ctx, skillsAction, input.NodeID, outcome)
	if err != nil {
		return nil, err
	}
	s.events.Publish(events.SettingsUpdated, nil)
	return nil, nil
}

func (s *Service) saveSkills(ctx context.Context, nodeID string, on, off []string) error {
	return pgx.BeginFunc(ctx, s.database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		if err := queries.TurnAgentSkillsOn(ctx, store.TurnAgentSkillsOnParams{NodeID: nodeID, Skills: on}); err != nil {
			return fmt.Errorf("turn skills on: %w", err)
		}
		if err := queries.TurnAgentSkillsOff(ctx, store.TurnAgentSkillsOffParams{NodeID: nodeID, Skills: off}); err != nil {
			return fmt.Errorf("turn skills off: %w", err)
		}
		now, err := queries.ListAgentSkillsOff(ctx, store.ListAgentSkillsOffParams{NodeID: nodeID, RowLimit: nodelink.MostSkillsTurnedOff + 1})
		if err != nil {
			return fmt.Errorf("count the skills that are off: %w", err)
		}
		if len(now) > nodelink.MostSkillsTurnedOff {
			return errTooManySkills
		}
		return nil
	})
}
