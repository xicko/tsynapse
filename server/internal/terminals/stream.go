package terminals

import (
	"net/http"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/httperror"
)

func (s *Service) stream(response http.ResponseWriter, request *http.Request) {
	joined, err := s.join(request)
	if err != nil {
		httperror.Report(response, request, err)
		return
	}
	whyNot, err := s.whyNotShown(request.Context(), joined)
	if err != nil {
		httperror.Report(response, request, err)
		return
	}
	arriving, err := arrivalOf(request)
	if err != nil {
		httperror.Report(response, request, err)
		return
	}
	if !s.arrive() {
		httperror.WriteFor(response, request, http.StatusServiceUnavailable, "the hub is stopping")
		return
	}
	defer s.active.Done()
	connection, err := websocket.Accept(response, request, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		s.dependencies.Logger.Debug("accept a terminal socket", "error", err)
		return
	}
	if whyNot != "" {
		_ = connection.Close(websocket.StatusPolicyViolation, whyNot)
		return
	}
	connection.SetReadLimit(messageLimit)
	s.show(request, joined, newViewer(joined, connection, s.limits, arriving))
}

func (s *Service) join(request *http.Request) (*session, error) {
	owner, err := ownerOf(request.Context())
	if err != nil {
		return nil, err
	}
	return s.find(request.Context(), owner, chi.URLParam(request, "terminalId"))
}

func (s *Service) show(request *http.Request, joined *session, arriving *viewer) {
	replaced, refusal := joined.attach(arriving)
	if refusal != nil {
		_ = arriving.connection.Close(refusal.status, refusal.reason)
		return
	}
	if replaced != nil {
		replaced.dismiss(statusReplaced, "the terminal was opened elsewhere")
	}
	joined.tellWhetherWatched()
	if deviceOf(request.Context()) != joined.openedBy {
		s.noteGuest(request.Context(), joined.terminal.place())
	}
	if arriving.serve(request.Context()) || joined.isLost() {
		s.forget(joined)
		return
	}
	joined.detach(arriving, s.dependencies.Now())
	joined.tellWhetherWatched()
}
