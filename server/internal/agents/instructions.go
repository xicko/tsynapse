package agents

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	instructionsAction = "agent.instructions"
	mostInstructions   = 8
)

var (
	instructionObstacles = []string{nodelink.InstructionsElsewhere, nodelink.InstructionsLarge, nodelink.InstructionsUnreadable}

	errNoInstructions      = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "show the instructions for agents"))
	errInstructionsChanged = huma.Error412PreconditionFailed("this file changed on the computer in the meantime")
	errInstructionsPrivate = huma.Error403Forbidden("the instructions on a computer belong to a person, and this device has no owner")
)

type AgentInstructionsInput struct {
	NodeID    string `query:"nodeId" required:"true" minLength:"1" maxLength:"64"`
	Directory string `query:"directory" maxLength:"1000" doc:"A folder where agents may work. Without it only the personal files are listed"`
}

type AgentInstructionFile struct {
	Name     string `json:"name" enum:"CLAUDE.md,AGENTS.md" doc:"Claude Code reads CLAUDE.md, Codex and others read AGENTS.md"`
	Personal bool   `json:"personal" doc:"It belongs to the user of the computer and counts in every folder"`
	Path     string `json:"path" doc:"Where the file is, after links are followed"`
	Text     string `json:"text"`
	Version  string `json:"version,omitempty" doc:"Names this content. Missing when there is no such file yet"`
	Obstacle string `json:"obstacle,omitempty" enum:"elsewhere,large,unreadable" doc:"Why the text is missing: the file leads out of the folders where agents may work, it is too large, or it is no text"`
}

type AgentInstructionList struct {
	Items []AgentInstructionFile `json:"items" nullable:"false" doc:"Those of the folder first"`
}

type SaveAgentInstructionsInput struct {
	Body struct {
		NodeID    string `json:"nodeId" minLength:"1" maxLength:"64"`
		Directory string `json:"directory,omitempty" maxLength:"1000" doc:"Without it the personal file is saved"`
		Name      string `json:"name" enum:"CLAUDE.md,AGENTS.md"`
		Version   string `json:"version,omitempty" maxLength:"64" doc:"The version that was read. The file is saved only while it is still this one. Without it the file has to be new"`
		Text      string `json:"text" maxLength:"131072"`
	}
}

func (s *Service) registerInstructions(api huma.API) {
	huma.Register(api, core.Operation("list-agent-instructions", http.MethodGet, "/agent-instructions", tag, "Read the files that tell agents how to work, those of a folder and those of the user of a node", http.StatusOK), s.listInstructions)
	huma.Register(api, core.Operation("save-agent-instructions", http.MethodPut, "/agent-instructions", tag, "Save a file that tells agents how to work, unless it changed since it was read", http.StatusNoContent), s.saveInstructions)
}

func instructionsAllowed(ctx context.Context) error {
	caller, err := callerOf(ctx)
	if err == nil && caller.Login == "" {
		err = errInstructionsPrivate
	}
	return err
}

func (s *Service) listInstructions(ctx context.Context, input *AgentInstructionsInput) (*PrivateOutput[AgentInstructionList], error) {
	if err := instructionsAllowed(ctx); err != nil {
		return nil, err
	}
	var found nodelink.AgentInstructions
	err := s.call(ctx, listTimeout, input.NodeID, nodelink.MethodAgentInstructions, nodelink.AgentInstructionsWanted{Directory: input.Directory}, &found)
	if err != nil {
		return nil, instructionsProblem(err)
	}
	list := AgentInstructionList{Items: []AgentInstructionFile{}}
	for _, file := range found.Files[:min(len(found.Files), mostInstructions)] {
		if file.Name != nodelink.InstructionsForClaude && file.Name != nodelink.InstructionsForAll {
			continue
		}
		list.Items = append(list.Items, AgentInstructionFile{
			Name: file.Name, Personal: file.Personal, Path: shorten.Counted(file.Path, filePathLimit), Text: file.Text, Version: file.Version,
			Obstacle: known(file.Obstacle, instructionObstacles, nodelink.InstructionsUnreadable),
		})
	}
	return &PrivateOutput[AgentInstructionList]{CacheControl: privateAnswer, Body: list}, nil
}

func (s *Service) saveInstructions(ctx context.Context, input *SaveAgentInstructionsInput) (*core.Empty, error) {
	if err := instructionsAllowed(ctx); err != nil {
		return nil, err
	}
	if err := s.needPhoneToInstruct(ctx, input); err != nil {
		return nil, err
	}
	wanted := input.Body
	var answer nodelink.AgentInstructionsSaved
	err := s.call(ctx, listTimeout, wanted.NodeID, nodelink.MethodAgentSaveInstructions, nodelink.AgentInstructionsChange{
		Directory: wanted.Directory, Name: wanted.Name, Version: wanted.Version, Text: wanted.Text,
	}, &answer)
	outcome := core.OutcomeOf(err)
	if err == nil && !answer.Saved {
		outcome = core.Failed
	}
	s.record(ctx, instructionsAction, wanted.NodeID, outcome)
	if err != nil {
		return nil, instructionsProblem(err)
	}
	if !answer.Saved {
		return nil, errInstructionsChanged
	}
	return nil, nil
}

func instructionsProblem(err error) error {
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return errNoInstructions
	}
	return core.NodeError(err)
}
