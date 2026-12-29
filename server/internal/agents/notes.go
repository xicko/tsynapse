package agents

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	deleteNoteAction = "agent.note.delete"
)

var (
	errNoNotes      = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "show the notes of Claude Code"))
	errNoteChanged  = huma.Error412PreconditionFailed("Claude Code changed this note in the meantime")
	errNotesPrivate = huma.Error403Forbidden("the notes on a computer belong to a person, and this device has no owner")
)

type AgentNotesInput struct {
	NodeID    string `query:"nodeId" required:"true" minLength:"1" maxLength:"64"`
	Directory string `query:"directory" required:"true" minLength:"1" maxLength:"1000" doc:"A folder where agents may work. All folders of one repository have the same notes"`
}

type AgentNoteInput struct {
	Name string `path:"name" minLength:"1" maxLength:"255" doc:"The name of its file"`
	AgentNotesInput
}

type DeleteAgentNoteInput struct {
	AgentNoteInput
	Version string `query:"version" required:"true" minLength:"1" maxLength:"64" doc:"The version that was read. The note is deleted only while it is still this one"`
}

type AgentNote struct {
	Name      string     `json:"name" doc:"The name of its file"`
	Title     string     `json:"title"`
	About     string     `json:"about,omitempty" doc:"What the note says about itself, as plain text"`
	ChangedAt *time.Time `json:"changedAt,omitempty"`
}

type AgentNoteList struct {
	Items    []AgentNote `json:"items" nullable:"false" doc:"The last changed first"`
	Complete bool        `json:"complete" doc:"False when there are more notes than the computer lists"`
}

type AgentNoteText struct {
	Text    string `json:"text" doc:"Markdown"`
	Version string `json:"version"`
}

func (s *Service) registerNotes(api huma.API) {
	huma.Register(api, core.Operation("list-agent-notes", http.MethodGet, "/agent-notes", tag, "List what Claude Code noted for itself about a project", http.StatusOK), s.listNotes)
	huma.Register(api, core.Operation("read-agent-note", http.MethodGet, "/agent-notes/{name}", tag, "Read one note of Claude Code", http.StatusOK), s.readNote)
	huma.Register(api, core.Operation("delete-agent-note", http.MethodDelete, "/agent-notes/{name}", tag, "Delete one note of Claude Code, and its line in the index of the notes", http.StatusNoContent), s.deleteNote)
}

func (s *Service) listNotes(ctx context.Context, input *AgentNotesInput) (*PrivateOutput[AgentNoteList], error) {
	var found nodelink.AgentNotes
	if err := s.askAboutNotes(ctx, input.NodeID, nodelink.MethodAgentNotes, nodelink.AgentNotesWanted{Directory: input.Directory}, &found); err != nil {
		return nil, err
	}
	list := AgentNoteList{Items: []AgentNote{}, Complete: found.Complete && len(found.Notes) <= nodelink.MostNotes}
	for _, note := range found.Notes[:min(len(found.Notes), nodelink.MostNotes)] {
		if note.Name == "" || len(note.Name) > nodelink.LongestNoteName {
			continue
		}
		list.Items = append(list.Items, AgentNote{
			Name: note.Name, Title: shorten.Line(note.Title, nodelink.LongestNoteTitle), About: shorten.Line(note.About, nodelink.LongestNoteAbout), ChangedAt: clock.Known(note.ChangedAt),
		})
	}
	return &PrivateOutput[AgentNoteList]{CacheControl: privateAnswer, Body: list}, nil
}

func (s *Service) readNote(ctx context.Context, input *AgentNoteInput) (*PrivateOutput[AgentNoteText], error) {
	var read nodelink.AgentNoteRead
	if err := s.askAboutNotes(ctx, input.NodeID, nodelink.MethodAgentNote, nodelink.AgentNoteWanted{Directory: input.Directory, Name: input.Name}, &read); err != nil {
		return nil, err
	}
	return &PrivateOutput[AgentNoteText]{CacheControl: privateAnswer, Body: AgentNoteText{Text: shorten.Counted(read.Text, nodelink.InstructionsLimit), Version: read.Version}}, nil
}

func (s *Service) deleteNote(ctx context.Context, input *DeleteAgentNoteInput) (*core.Empty, error) {
	var answer nodelink.AgentNoteDeleted
	err := s.askAboutNotes(ctx, input.NodeID, nodelink.MethodAgentDeleteNote, nodelink.AgentNoteDelete{Directory: input.Directory, Name: input.Name, Version: input.Version}, &answer)
	if err == nil && !answer.Deleted {
		err = errNoteChanged
	}
	outcome := core.Succeeded
	if err != nil {
		outcome = core.Failed
	}
	s.record(ctx, deleteNoteAction, input.NodeID, outcome)
	return nil, err
}

func (s *Service) askAboutNotes(ctx context.Context, nodeID, method string, parameters, answer any) error {
	caller, err := callerOf(ctx)
	if err != nil {
		return err
	}
	if caller.Login == "" {
		return errNotesPrivate
	}
	err = s.call(ctx, listTimeout, nodeID, method, parameters, answer)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return errNoNotes
	}
	return core.NodeError(err)
}
