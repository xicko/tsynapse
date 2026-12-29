package terminals

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const tag = "terminals"

type Terminal struct {
	ID        string    `json:"id" format:"uuid"`
	NodeID    string    `json:"nodeId"`
	DeviceID  string    `json:"deviceId,omitempty" doc:"The phone that is shown live over ADB. nodeId is the computer that reaches it"`
	Directory string    `json:"directory,omitempty"`
	OpenedBy  string    `json:"openedBy,omitempty" doc:"The device that opened it. On another computer, any other computer has to join it first"`
	CreatedAt time.Time `json:"createdAt"`
	Running   string    `json:"running,omitempty" doc:"The program in front of the shell. Absent at a prompt and when the node is too old to say"`
	Away      bool      `json:"away,omitempty" doc:"The node is not connected, and the terminal waits there"`
	Ended     bool      `json:"ended,omitempty" doc:"The shell is over. Its last output stays for a while"`

	Tmux *TerminalTmux `json:"tmux,omitempty" doc:"The tmux session that this terminal shows. It goes on when the terminal is closed"`
}

type TerminalList struct {
	Items []Terminal `json:"items" nullable:"false"`
}

type OpenTerminalInput struct {
	IdempotencyKey string `header:"Idempotency-Key" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one terminal. The same request sent again with it answers with the terminal that it opened, as long as that one is there"`
	Body           struct {
		NodeID    string   `json:"nodeId,omitempty" maxLength:"64" doc:"The computer whose shell to open. Either this or deviceId is needed"`
		DeviceID  string   `json:"deviceId,omitempty" maxLength:"64" doc:"The Android phone to show live over ADB. The hub picks the computer"`
		Arguments []string `json:"arguments,omitempty" maxItems:"200" doc:"What to run after adb, such as logcat. Only with deviceId. Without it, the shell of the phone"`
		Directory string   `json:"directory,omitempty" maxLength:"1000" doc:"Only with nodeId"`
		Columns   uint16   `json:"columns,omitempty" minimum:"1" maximum:"1000" default:"80"`
		Rows      uint16   `json:"rows,omitempty" minimum:"1" maximum:"1000" default:"24"`

		WithoutTmux bool   `json:"withoutTmux,omitempty" doc:"Let the new shell end with the node of its computer. Without this, a shell runs in a tmux of tsynapse where tmux 3.3 or newer is installed, so that it goes on when the node restarts"`
		Foreground  string `json:"foreground,omitempty" pattern:"^#[0-9a-fA-F]{6}$" doc:"The colour of plain text on this screen, for programs that ask for it"`
		Background  string `json:"background,omitempty" pattern:"^#[0-9a-fA-F]{6}$" doc:"The colour behind the text on this screen, for programs that ask for it"`

		Tmux *TmuxChoice `json:"tmux,omitempty" doc:"The tmux session to show instead of a new shell. Only with nodeId, and without directory"`

		Typed string `json:"typed,omitempty" maxLength:"2000" pattern:"^[^\\x00-\\x1f\\x7f-\\x9f]*$" patternDescription:"one line without control characters" doc:"What the hub types at the prompt of the new shell. It never presses Enter, so a person reads it there and starts it. Only with nodeId, and without tmux"`
	}
}

func (i *OpenTerminalInput) Resolve(huma.Context) []error {
	body := i.Body
	if (body.NodeID == "") == (body.DeviceID == "") {
		return []error{&huma.ErrorDetail{Location: "body", Message: "name either nodeId or deviceId"}}
	}
	if body.DeviceID == "" && len(body.Arguments) > 0 || body.DeviceID != "" && body.Directory != "" {
		return []error{&huma.ErrorDetail{Location: "body", Message: "arguments belong to deviceId, and directory to nodeId"}}
	}
	if body.Tmux != nil && (body.NodeID == "" || body.Directory != "") {
		return []error{&huma.ErrorDetail{Location: "body", Message: "tmux belongs to nodeId, and its windows have their own folders"}}
	}
	if body.Typed != "" && (body.NodeID == "" || body.Tmux != nil) {
		return []error{&huma.ErrorDetail{Location: "body.typed", Message: "typed belongs to a new shell of nodeId"}}
	}
	return nil
}

type PathInput struct {
	TerminalID string `path:"terminalId" format:"uuid"`
}

func (s *Service) Register(api huma.API, sockets chi.Router) {
	huma.Register(api, core.Operation("list-terminals", http.MethodGet, "/terminals", tag, "List the caller's open terminals", http.StatusOK), s.listTerminals)
	huma.Register(api, core.Operation("open-terminal", http.MethodPost, "/terminals", tag, "Open a terminal on a node, or show a phone live", http.StatusCreated), s.openTerminal)
	huma.Register(api, core.Operation("close-terminal", http.MethodDelete, "/terminals/{terminalId}", tag, "Close a terminal", http.StatusNoContent), s.closeTerminal)
	huma.Register(api, core.Operation("list-terminal-folders", http.MethodGet, "/terminal-folders", tag, "List the folders of a node that complete a typed path", http.StatusOK), s.listFolders)
	huma.Register(api, core.Operation("list-terminal-projects", http.MethodGet, "/terminal-projects", tag, "List the commands that the projects on a node name", http.StatusOK), s.listProjects)
	huma.Register(api, pictureOperation(), s.pastePicture)
	s.registerJoining(api)
	s.registerTmux(api)
	s.registerAgents(api)
	sockets.Get("/terminals/{terminalId}/stream", s.stream)
}

func (s *Service) listTerminals(ctx context.Context, _ *core.Empty) (*core.Output[TerminalList], error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	items, err := s.list(ctx, owner)
	if err != nil {
		return nil, err
	}
	return &core.Output[TerminalList]{Body: TerminalList{Items: items}}, nil
}

func (s *Service) openTerminal(ctx context.Context, input *OpenTerminalInput) (*core.Created[Terminal], error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	opened, err := s.openOnce(ctx, owner, input)
	if err != nil {
		return nil, err
	}
	return &core.Created[Terminal]{Location: httpx.BasePath + "/terminals/" + opened.ID, Body: opened}, nil
}

func (s *Service) closeTerminal(ctx context.Context, input *PathInput) (*core.Empty, error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	return nil, s.close(ctx, owner, input.TerminalID)
}

func ownerOf(ctx context.Context) (string, error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return "", huma.Error401Unauthorized("the caller is unknown")
	}
	if caller.Login == "" {
		return "", huma.Error403Forbidden("a terminal belongs to a person, and this device has no owner")
	}
	return caller.Login, nil
}
