package terminals

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type TerminalProjectsInput struct {
	NodeID string `query:"nodeId" required:"true" minLength:"1" maxLength:"64"`
}

type ProjectTask struct {
	Name string `json:"name" example:"test"`
	Line string `json:"line" doc:"The command as it is typed in the folder" example:"npm run test"`
	Does string `json:"does,omitempty" doc:"The start of what the command runs, when the project tells it" example:"vitest run"`
}

type TerminalProject struct {
	Folder string        `json:"folder"`
	Tasks  []ProjectTask `json:"tasks" nullable:"false"`
}

type TerminalProjectList struct {
	Items    []TerminalProject `json:"items" nullable:"false" doc:"The project that changed last comes first"`
	Complete bool              `json:"complete" doc:"False when there are more, or when the computer is too old to look"`
}

func (s *Service) listProjects(ctx context.Context, input *TerminalProjectsInput) (*core.Output[TerminalProjectList], error) {
	if _, err := ownerOf(ctx); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, foldersTimeout)
	defer cancel()
	var answer nodelink.TerminalProjects
	err := s.dependencies.Nodes.Call(ctx, input.NodeID, nodelink.MethodTerminalProjects, struct{}{}, &answer)
	if err != nil && !nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, core.NodeError(err)
	}
	list := TerminalProjectList{Items: []TerminalProject{}, Complete: answer.Complete}
	for _, project := range answer.Projects[:min(len(answer.Projects), nodelink.MostProjects)] {
		tasks := make([]ProjectTask, 0, len(project.Tasks))
		for _, task := range project.Tasks[:min(len(project.Tasks), nodelink.MostProjectTasks)] {
			tasks = append(tasks, ProjectTask(task))
		}
		list.Items = append(list.Items, TerminalProject{Folder: project.Folder, Tasks: tasks})
	}
	return &core.Output[TerminalProjectList]{Body: list}, nil
}
