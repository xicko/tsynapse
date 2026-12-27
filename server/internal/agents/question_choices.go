package agents

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	tightFrom     = 90
	roomKnownFor  = time.Hour
	pausedProblem = "its agents are paused"
)

const (
	rankChosen = iota
	rankKnown
	rankUnknown
	rankTight
)

type AgentQuestionChoicesInput struct {
	NodeID   string `query:"nodeId" maxLength:"64" doc:"The computer that the owner chose for questions"`
	Provider string `query:"provider" maxLength:"40" doc:"The agent that the owner chose for questions. What was chosen comes first as long as it can work"`
}

type AgentQuestionChoice struct {
	NodeID   string     `json:"nodeId"`
	Provider string     `json:"provider" doc:"For example claude or codex"`
	Left     *float64   `json:"left,omitempty" doc:"What is left of the fullest limit of its account, in percent. Missing when nobody knows it, also when it was read more than an hour ago"`
	ResetsAt *time.Time `json:"resetsAt,omitempty" doc:"When that limit starts again"`
	Effort   string     `json:"effort,omitempty" doc:"The least effort that the agent offers with its usual model. Missing when it offers none"`
	Chosen   bool       `json:"chosen,omitempty" doc:"It is what the owner chose"`
	Reason   string     `json:"reason" doc:"Why it has this place in the list, in words" translate:"yes"`
}

type AgentQuestionObstacle struct {
	NodeID   string `json:"nodeId"`
	Provider string `json:"provider,omitempty" doc:"Missing when no agent of this computer can answer"`
	Message  string `json:"message" translate:"yes"`
}

type AgentQuestionChoiceList struct {
	Items     []AgentQuestionChoice   `json:"items" nullable:"false" doc:"Who can answer a question now, the best first"`
	Obstacles []AgentQuestionObstacle `json:"obstacles" nullable:"false" doc:"Why the others on connected computers cannot"`
}

type candidate struct {
	core.AgentPlace
	effort    string
	room      core.AgentRoom
	isKnown   bool
	isChosen  bool
	onBattery bool
}

func (s *Service) registerQuestionChoices(api huma.API) {
	huma.Register(api, core.Operation("list-agent-question-choices", http.MethodGet, "/agent-question-choices", tag, "List who can answer a question that names no computer, no agent and no folder, the best first", http.StatusOK), s.listQuestionChoices)
}

func (s *Service) UseRooms(rooms core.AgentRooms) {
	s.rooms = rooms
}

func (s *Service) listQuestionChoices(ctx context.Context, input *AgentQuestionChoicesInput) (*core.Output[AgentQuestionChoiceList], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	found, obstacles, err := s.whoCanAnswer(ctx, input.NodeID, input.Provider)
	if err != nil {
		return nil, err
	}
	list := AgentQuestionChoiceList{Items: make([]AgentQuestionChoice, 0, len(found)), Obstacles: obstacles}
	for index, one := range found {
		list.Items = append(list.Items, one.shown(found[:index]))
	}
	return &core.Output[AgentQuestionChoiceList]{Body: list}, nil
}

func (s *Service) whoCanAnswer(ctx context.Context, nodeID, provider string) ([]candidate, []AgentQuestionObstacle, error) {
	told, problems := s.askProviders(ctx)
	rooms, err := s.knownRooms(ctx)
	if err != nil {
		return nil, nil, err
	}
	paused, unplugged := s.pausedNodes(ctx), s.unplugged(ctx)
	obstacles := []AgentQuestionObstacle{}
	for _, problem := range problems {
		obstacles = append(obstacles, AgentQuestionObstacle{NodeID: problem.NodeID, Message: problem.Message})
	}
	var found []candidate
	for _, node := range told {
		if slices.Contains(paused, node.nodeID) {
			obstacles = append(obstacles, AgentQuestionObstacle{NodeID: node.nodeID, Message: pausedProblem})
			continue
		}
		for _, offered := range node.Providers {
			place := core.AgentPlace{NodeID: node.nodeID, Provider: offered.Name}
			if message := whyNoAnswer(offered); message != "" {
				obstacles = append(obstacles, AgentQuestionObstacle{NodeID: place.NodeID, Provider: place.Provider, Message: message})
				continue
			}
			room, isKnown := rooms[place]
			found = append(found, candidate{
				AgentPlace: place, effort: leastEffort(offered), room: room, isKnown: isKnown && s.stillHolds(room),
				isChosen:  isChosenFor(place, nodeID, provider),
				onBattery: slices.Contains(unplugged, node.nodeID),
			})
		}
	}
	slices.SortStableFunc(found, compareCandidates)
	return found, obstacles, nil
}

func whyNoAnswer(provider nodelink.AgentProvider) string {
	if provider.Problem == "" && !slices.Contains(provider.Offers, nodelink.AgentOffersQuestion) {
		return errNoQuestions.Error()
	}
	return shorten.Line(provider.Problem, detailLimit)
}

func isChosenFor(place core.AgentPlace, nodeID, provider string) bool {
	return (nodeID != "" || provider != "") && cmp.Or(nodeID, place.NodeID) == place.NodeID && cmp.Or(provider, place.Provider) == place.Provider
}

func leastEffort(provider nodelink.AgentProvider) string {
	efforts := namesOf(provider.Efforts)
	if len(efforts) == 0 {
		return ""
	}
	return efforts[0]
}

func (s *Service) knownRooms(ctx context.Context) (map[core.AgentPlace]core.AgentRoom, error) {
	if s.rooms == nil {
		return nil, nil
	}
	rooms, err := s.rooms.Rooms(ctx)
	if err != nil {
		return nil, fmt.Errorf("read how much room the accounts of agents have: %w", err)
	}
	return rooms, nil
}

func (s *Service) stillHolds(room core.AgentRoom) bool {
	return room.Used > tightFrom || s.now().Sub(room.MeasuredAt) <= roomKnownFor
}

func (s *Service) unplugged(ctx context.Context) []string {
	devices, err := s.devices.List(ctx)
	if err != nil {
		s.logger.Error("find the computers that run on battery", "error", err)
	}
	var nodeIDs []string
	for _, device := range devices {
		if !device.BatteryAt.IsZero() && !device.Charging {
			nodeIDs = append(nodeIDs, device.ID)
		}
	}
	return nodeIDs
}

func (c candidate) left() float64 {
	return 100 - math.Round(c.room.Used)
}

func (c candidate) rank() int {
	switch {
	case c.isChosen && (!c.isKnown || c.room.Used < fullyUsed):
		return rankChosen
	case !c.isKnown:
		return rankUnknown
	case c.room.Used > tightFrom:
		return rankTight
	default:
		return rankKnown
	}
}

func compareCandidates(one, other candidate) int {
	return cmp.Or(
		cmp.Compare(one.rank(), other.rank()), cmp.Compare(other.left(), one.left()), compareTruths(one.onBattery, other.onBattery),
		cmp.Compare(one.NodeID, other.NodeID), cmp.Compare(one.Provider, other.Provider),
	)
}

func compareTruths(one, other bool) int {
	switch {
	case one == other:
		return 0
	case one:
		return 1
	default:
		return -1
	}
}

func (c candidate) shown(before []candidate) AgentQuestionChoice {
	choice := AgentQuestionChoice{NodeID: c.NodeID, Provider: c.Provider, Effort: c.effort, Chosen: c.isChosen, Reason: c.reason(before)}
	if c.isKnown {
		left := c.left()
		choice.Left, choice.ResetsAt = &left, c.room.ResetsAt
	}
	return choice
}

func (c candidate) reason(before []candidate) string {
	isEqual := func(other candidate) bool { return other.rank() == c.rank() && other.left() == c.left() }
	switch {
	case c.rank() == rankChosen:
		return "you chose it"
	case !c.isKnown:
		return "its limits are not known"
	case c.room.Used >= fullyUsed:
		return "its account is used up"
	case c.rank() == rankTight:
		return "its account is nearly used up"
	case !slices.ContainsFunc(before, func(other candidate) bool { return other.rank() == rankKnown }):
		return "its account has the most usage left"
	case c.onBattery && slices.ContainsFunc(before, func(other candidate) bool { return isEqual(other) && !other.onBattery }):
		return "it has as much usage left, but runs on battery"
	case slices.ContainsFunc(before, isEqual):
		return "it has as much usage left"
	default:
		return "its account has less usage left"
	}
}
