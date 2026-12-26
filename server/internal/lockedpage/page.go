package lockedpage

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
	"golang.org/x/net/html/charset"

	"github.com/xicko/tsynapse/server/internal/deadline"
	"github.com/xicko/tsynapse/server/internal/httpx"
)

const (
	MediaType = "text/html"
	MostBytes = 16 << 20

	lock = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; media-src data: blob:; " +
		"base-uri 'none'; form-action 'none'; sandbox allow-scripts; "
	features     = "camera=(), microphone=(), geolocation=(), display-capture=(), usb=(), bluetooth=(), serial=(), hid=(), payment=(), local-fonts=()"
	documentName = "document"
	withReplies  = "?replies=true"
	sameHost     = "'self'"
	byteOrder    = "\uFEFF"
	patience     = 30 * time.Second
	lookedAt     = 512
)

var (
	plainHost = regexp.MustCompile(`^[0-9A-Za-z.-]+(:[0-9]+)?$`)

	//go:embed view.html
	viewText string
	view     = template.Must(template.New("page").Parse(viewText))

	//go:embed replies.html
	replies string

	errOnlyFramed = huma.Error403Forbidden("this page is only shown in its frame")
	errNotAPage   = huma.Error404NotFound("this file is no page")
)

type Input struct {
	Replies bool   `query:"replies" doc:"With it the page can offer a text, which the view passes on to the app. The app shows it to the owner and never uses it by itself"`
	Into    string `header:"Sec-Fetch-Dest"`
	host    string
}

func (i *Input) Resolve(ctx huma.Context) []error {
	i.host = ctx.Host()
	return nil
}

func HasItsName(name string) bool {
	ending := strings.ToLower(path.Ext(name))
	return ending == ".html" || ending == ".htm"
}

func isText(content []byte) bool {
	return strings.HasPrefix(http.DetectContentType(content[:min(len(content), lookedAt)]), "text/")
}

type frame struct {
	Title    string
	Document string
	Replies  bool
}

func Frame(input Input, title, place string, framers []string, logger *slog.Logger) (*huma.StreamResponse, error) {
	shown := frame{Title: title, Document: documentName, Replies: input.Replies}
	if input.Replies {
		shown.Document += withReplies
	}
	var written bytes.Buffer
	if err := view.Execute(&written, shown); err != nil {
		return nil, fmt.Errorf("write the frame of a page: %w", err)
	}
	policy := lock + "frame-src " + strings.Join(documentAddresses(input.host, place), " ") + "; frame-ancestors " + strings.Join(append([]string{sameHost}, framers...), " ")
	return send(written.Bytes(), policy, "(response-origin)", logger), nil
}

func Document(input Input, open func() (io.ReadCloser, error), logger *slog.Logger) (*huma.StreamResponse, error) {
	if input.Into != "" && input.Into != "iframe" {
		return nil, errOnlyFramed
	}
	content, err := open()
	if err != nil {
		return nil, err
	}
	defer content.Close()
	written, err := io.ReadAll(io.LimitReader(content, MostBytes))
	if err != nil {
		return nil, fmt.Errorf("read a page: %w", err)
	}
	if !isText(written) {
		return nil, errNotAPage
	}
	written = bytes.TrimPrefix(inUTF8(written), []byte(byteOrder))
	if input.Replies {
		written = append([]byte(replies), written...)
	}
	return send(written, lock+"frame-src 'none'", "()", logger), nil
}

func inUTF8(content []byte) []byte {
	if utf8.Valid(content) {
		return content
	}
	encoding, _, _ := charset.DetermineEncoding(content, MediaType)
	read, err := encoding.NewDecoder().Bytes(content)
	if err != nil {
		return content
	}
	return read
}

func send(content []byte, policy, connections string, logger *slog.Logger) *huma.StreamResponse {
	return &huma.StreamResponse{Body: func(response huma.Context) {
		response.SetHeader("Cache-Control", "no-store")
		response.SetHeader("Connection-Allowlist", connections)
		response.SetHeader("Content-Length", strconv.Itoa(len(content)))
		response.SetHeader("Content-Security-Policy", policy)
		response.SetHeader("Content-Type", MediaType+"; charset=utf-8")
		response.SetHeader("Permissions-Policy", features)
		response.SetHeader("Referrer-Policy", "no-referrer")
		response.SetHeader("X-Content-Type-Options", "nosniff")
		response.SetHeader("X-DNS-Prefetch-Control", "off")
		response.SetStatus(http.StatusOK)
		if err := deadline.Send(response.Context(), response, bytes.NewReader(content), int64(len(content)), patience); err != nil {
			logger.Debug("a page was not sent to its end", "error", err)
		}
	}}
}

func documentAddresses(host, place string) []string {
	if !plainHost.MatchString(host) {
		return []string{sameHost}
	}
	address := host + httpx.BasePath + place + "/" + documentName
	return []string{"http://" + address, "https://" + address}
}

func Describe(operation huma.Operation) huma.Operation {
	operation.Description = "The page may run its own scripts. It reaches no network, no storage, not the hub and not the app."
	operation.Responses = map[string]*huma.Response{"200": {Description: "A page for a browser", Content: map[string]*huma.MediaType{MediaType: {Schema: &huma.Schema{Type: huma.TypeString}}}}}
	return operation
}
