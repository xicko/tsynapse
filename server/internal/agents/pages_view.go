package agents

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/deadline"
)

const (
	pageLock = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; media-src data: blob:; " +
		"base-uri 'none'; form-action 'none'; sandbox allow-scripts; "
	pageFeatures = "camera=(), microphone=(), geolocation=(), display-capture=(), usb=(), bluetooth=(), serial=(), hid=(), payment=(), local-fonts=()"
	documentName = "document"
	withReplies  = "?replies=true"
	sameHost     = "'self'"
	byteOrder    = "\uFEFF"
)

var (
	plainHost = regexp.MustCompile(`^[0-9A-Za-z.-]+(:[0-9]+)?$`)

	//go:embed page_view.html
	pageViewText string
	pageView     = template.Must(template.New("page").Parse(pageViewText))

	//go:embed page_replies.html
	pageReplies string

	errOnlyFramed = huma.Error403Forbidden("this page is only shown in its frame")
)

type shownPage struct {
	Title    string
	Document string
	Replies  bool
}

func (s *Service) ShowPagesIn(origins []string) {
	s.origins = append(s.origins, origins...)
}

func (s *Service) viewPage(ctx context.Context, input *PageViewInput) (*huma.StreamResponse, error) {
	page, err := s.pageWith(ctx, &input.PagePathInput)
	if err != nil {
		return nil, problem(err)
	}
	shown := shownPage{Title: page.Title, Document: documentName, Replies: input.Replies}
	if input.Replies {
		shown.Document += withReplies
	}
	var written bytes.Buffer
	if err := pageView.Execute(&written, shown); err != nil {
		return nil, fmt.Errorf("write the frame of a page: %w", err)
	}
	policy := pageLock + "frame-src " + strings.Join(documentAddresses(input.host, page.ID.String()), " ") + "; frame-ancestors " + strings.Join(append([]string{sameHost}, s.origins...), " ")
	return s.sendPage(&written, int64(written.Len()), policy, "(response-origin)"), nil
}

func (s *Service) getPageDocument(ctx context.Context, input *PageViewInput) (*huma.StreamResponse, error) {
	if input.Into != "" && input.Into != "iframe" {
		return nil, errOnlyFramed
	}
	page, err := s.pageWith(ctx, &input.PagePathInput)
	if err != nil {
		return nil, problem(err)
	}
	content, err := s.contents.Open(ctx, page.ID)
	if err != nil {
		return nil, err
	}
	defer content.Close()
	written, err := io.ReadAll(content)
	if err != nil {
		return nil, fmt.Errorf("read a page: %w", err)
	}
	written = bytes.TrimPrefix(written, []byte(byteOrder))
	if input.Replies {
		written = append([]byte(pageReplies), written...)
	}
	return s.sendPage(bytes.NewReader(written), int64(len(written)), pageLock+"frame-src 'none'", "()"), nil
}

func (s *Service) sendPage(content io.Reader, length int64, policy, connections string) *huma.StreamResponse {
	return &huma.StreamResponse{Body: func(response huma.Context) {
		response.SetHeader("Cache-Control", privateAnswer)
		response.SetHeader("Connection-Allowlist", connections)
		response.SetHeader("Content-Length", strconv.FormatInt(length, 10))
		response.SetHeader("Content-Security-Policy", policy)
		response.SetHeader("Content-Type", pageType+"; charset=utf-8")
		response.SetHeader("Permissions-Policy", pageFeatures)
		response.SetHeader("Referrer-Policy", "no-referrer")
		response.SetHeader("X-Content-Type-Options", "nosniff")
		response.SetHeader("X-DNS-Prefetch-Control", "off")
		response.SetStatus(http.StatusOK)
		if err := deadline.Send(response.Context(), response, content, length, sendingPatience); err != nil {
			s.logger.Debug("a page was not sent to its end", "error", err)
		}
	}}
}

func documentAddresses(host, pageID string) []string {
	if !plainHost.MatchString(host) {
		return []string{sameHost}
	}
	address := host + "/api/v1/agent-pages/" + pageID + "/" + documentName
	return []string{"http://" + address, "https://" + address}
}
