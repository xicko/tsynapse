package agents

import (
	"context"
	"math"
	"time"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mostNames     = 20
	mostLimits    = 20
	mostCommands  = 500
	filePathLimit = 4096
)

type AgentLimit struct {
	Name     string     `json:"name" doc:"For example 5 hours"`
	Used     int64      `json:"used" minimum:"0" maximum:"100" doc:"Percent"`
	ResetsAt *time.Time `json:"resetsAt,omitempty"`

	WindowMinutes int64 `json:"windowMinutes,omitempty" minimum:"0" doc:"How long the limit counts before it starts again. Missing when the computer did not tell it"`
}

type AgentCommand struct {
	Name   string `json:"name"`
	About  string `json:"about,omitempty"`
	Hint   string `json:"hint,omitempty" doc:"What can follow it"`
	Insert string `json:"insert" doc:"What belongs into the message"`
}

type AgentCommandList struct {
	Items []AgentCommand `json:"items" nullable:"false"`
}

type AgentFileSearch struct {
	Query string `query:"query" maxLength:"200" doc:"A part of the name or the path, or its letters in order"`
	Limit int    `query:"limit" minimum:"1" maximum:"50" default:"20"`
}

type FindAgentFilesInput struct {
	PathInput
	AgentFileSearch
}

type AgentPlaceInput struct {
	NodeID    string `query:"nodeId" required:"true" minLength:"1" maxLength:"64"`
	Provider  string `query:"provider" required:"true" minLength:"1" maxLength:"64"`
	Directory string `query:"directory" required:"true" minLength:"1" maxLength:"1000"`
}

type FindAgentPlaceFilesInput struct {
	AgentPlaceInput
	AgentFileSearch
}

func placeOf(session store.AgentSession) AgentPlaceInput {
	return AgentPlaceInput{NodeID: session.NodeID, Provider: session.Provider, Directory: workFolder(session)}
}

type AgentFile struct {
	Path   string `json:"path" doc:"Relative to the folder of the session"`
	Insert string `json:"insert" doc:"What belongs into the message"`
}

type AgentFileList struct {
	Items    []AgentFile `json:"items" nullable:"false" doc:"The closest first"`
	Complete bool        `json:"complete" doc:"False when the folder has more files than the computer could look at"`
}

func (s *Service) listCommands(ctx context.Context, input *PathInput) (*core.Output[AgentCommandList], error) {
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return nil, err
	}
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return nil, problem(err)
	}
	place := placeOf(session)
	return s.listPlaceCommands(ctx, &place)
}

func (s *Service) listPlaceCommands(ctx context.Context, place *AgentPlaceInput) (*core.Output[AgentCommandList], error) {
	skillsOff, err := s.skillsOff(ctx, place.NodeID)
	if err != nil {
		return nil, err
	}
	var answer nodelink.AgentCommands
	wanted := nodelink.AgentCommandsWanted{Provider: place.Provider, Directory: place.Directory, SkillsOff: skillsOff}
	if err := s.call(ctx, listTimeout, place.NodeID, nodelink.MethodAgentCommands, wanted, &answer); err != nil {
		return nil, core.NodeError(err)
	}
	list := AgentCommandList{Items: []AgentCommand{}}
	for _, command := range answer.Commands[:min(len(answer.Commands), mostCommands)] {
		if command.Name != "" && command.Insert != "" {
			list.Items = append(list.Items, AgentCommand{
				Name: shorten.Line(command.Name, toolLimit), About: shorten.Line(command.About, detailLimit), Hint: shorten.Line(command.Hint, toolLimit), Insert: shorten.Line(command.Insert, detailLimit),
			})
		}
	}
	return &core.Output[AgentCommandList]{Body: list}, nil
}

func (s *Service) findFiles(ctx context.Context, input *FindAgentFilesInput) (*core.Output[AgentFileList], error) {
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return nil, problem(err)
	}
	return s.findPlaceFiles(ctx, &FindAgentPlaceFilesInput{AgentPlaceInput: placeOf(session), AgentFileSearch: input.AgentFileSearch})
}

func (s *Service) findPlaceFiles(ctx context.Context, input *FindAgentPlaceFilesInput) (*core.Output[AgentFileList], error) {
	var answer nodelink.AgentFiles
	wanted := nodelink.AgentFilesWanted{Provider: input.Provider, Directory: input.Directory, Query: storable(input.Query), Limit: input.Limit}
	if err := s.call(ctx, listTimeout, input.NodeID, nodelink.MethodAgentFiles, wanted, &answer); err != nil {
		return nil, core.NodeError(err)
	}
	list := AgentFileList{Items: []AgentFile{}, Complete: answer.Complete}
	for _, file := range answer.Files[:min(len(answer.Files), input.Limit)] {
		if file.Path != "" && file.Insert != "" && len(file.Path) <= filePathLimit {
			list.Items = append(list.Items, AgentFile{Path: storable(file.Path), Insert: storable(file.Insert)})
		}
	}
	return &core.Output[AgentFileList]{Body: list}, nil
}

func namesOf(told []string) []string {
	var names []string
	for _, name := range told[:min(len(told), mostNames)] {
		if name = shorten.Line(name, toolLimit); name != "" {
			names = append(names, name)
		}
	}
	return names
}

func limitsOf(told []nodelink.AgentLimit) []AgentLimit {
	var limits []AgentLimit
	for _, limit := range told[:min(len(told), mostLimits)] {
		if name := shorten.Line(limit.Name, toolLimit); name != "" {
			limits = append(limits, AgentLimit{Name: name, Used: int64(math.Round(min(max(limit.Used, 0), 100))), ResetsAt: limit.ResetsAt, WindowMinutes: max(limit.WindowMinutes, 0)})
		}
	}
	return limits
}
