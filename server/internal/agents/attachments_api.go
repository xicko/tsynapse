package agents

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"mime"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"golang.org/x/image/webp"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/deadline"
	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	pictureLimit    = nodelink.PictureLimit
	attachmentLimit = 50 << 20
	longestSide     = 8000
	lookedAt        = 512

	binaryType   = "application/octet-stream"
	plainType    = "text/plain"
	portableType = "application/pdf"

	attachmentCaching = "private, max-age=604800, immutable"
	runsNothing       = "default-src 'none'; sandbox"
	attachmentGone    = "attachment-gone"
	sendingPatience   = 30 * time.Second
)

var (
	errOlderNode         = errors.New("this computer runs an older version of tsyn, which cannot take pictures and files. Update it")
	errAttachmentGone    = errors.New("an attachment is no longer on the hub, add it again")
	errUnknownAttachment = errors.New("there is no such attachment")

	errWrongType       = huma.Error415UnsupportedMediaType("an attachment is sent as " + binaryType)
	errPictureTooLarge = huma.NewError(http.StatusRequestEntityTooLarge, "a picture may have at most 10 MB")
)

var measuredPictures = map[string]func(io.Reader) (image.Config, error){
	"image/gif":  gif.DecodeConfig,
	"image/jpeg": jpeg.DecodeConfig,
	"image/png":  png.DecodeConfig,
	"image/webp": webp.DecodeConfig,
}

type AgentAttachment struct {
	ID        string `json:"id" format:"uuid"`
	Name      string `json:"name"`
	IsPage    bool   `json:"isPage,omitempty" doc:"Whether the hub can show it as a page: an HTML file of at most 16 MB"`
	MediaType string `json:"mediaType" doc:"Found in the content. PNG, JPEG, GIF and WebP are shown to the agent, everything else is a file that it can read"`
	SizeBytes int64  `json:"sizeBytes"`
}

type UploadAttachmentInput struct {
	Name    string `query:"name" required:"true" minLength:"1" maxLength:"255"`
	request huma.Context
}

func (i *UploadAttachmentInput) Resolve(ctx huma.Context) []error {
	i.request = ctx
	if mediaType, _, err := mime.ParseMediaType(ctx.Header("Content-Type")); err != nil || mediaType != binaryType {
		return []error{errWrongType}
	}
	return nil
}

type AttachmentPathInput struct {
	AttachmentID string `path:"attachmentId" format:"uuid"`
}

func uploadOperation() huma.Operation {
	operation := core.Operation("upload-agent-attachment", http.MethodPost, "/agent-attachments", tag, "Upload a picture or a file for a prompt or a message", http.StatusCreated)
	operation.Description = "A picture has at most 10 MB, any other file 50 MB. What goes with no prompt within 24 hours is deleted, everything else goes with the output of its session."
	operation.RequestBody = &huma.RequestBody{Required: true, Content: binaryContent()}
	return operation
}

func attachmentOperation() huma.Operation {
	operation := core.Operation("get-agent-attachment-content", http.MethodGet, "/agent-attachments/{attachmentId}/content", tag, "Get an attachment", http.StatusOK)
	operation.Description = "A picture comes with its own type, everything else only as a download."
	operation.Responses = map[string]*huma.Response{"200": {Description: "The whole attachment", Content: binaryContent()}}
	return operation
}

func binaryContent() map[string]*huma.MediaType {
	return map[string]*huma.MediaType{binaryType: {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}}}
}

func (s *Service) uploadAttachment(ctx context.Context, input *UploadAttachmentInput) (*core.Output[AgentAttachment], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	row, err := s.receiveAttachment(ctx, caller, input)
	if err != nil {
		return nil, err
	}
	return &core.Output[AgentAttachment]{Body: toAttachment(row)}, nil
}

func (s *Service) getAttachmentContent(ctx context.Context, input *AttachmentPathInput) (*huma.StreamResponse, error) {
	id, err := uuid.Parse(input.AttachmentID)
	if err != nil {
		return nil, problem(errUnknownAttachment)
	}
	row, err := s.findAttachment(ctx, id)
	if err != nil {
		return nil, problem(err)
	}
	content, err := s.contents.Open(ctx, id)
	if err != nil {
		return nil, err
	}
	return &huma.StreamResponse{Body: func(response huma.Context) {
		defer content.Close()
		response.SetHeader("Cache-Control", attachmentCaching)
		response.SetHeader("Content-Length", strconv.FormatInt(row.SizeBytes, 10))
		response.SetHeader("Content-Security-Policy", runsNothing)
		response.SetHeader("Referrer-Policy", "no-referrer")
		response.SetHeader("X-Content-Type-Options", "nosniff")
		if isPicture(row.MediaType) {
			response.SetHeader("Content-Disposition", filename.Disposition("inline", row.Name))
			response.SetHeader("Content-Type", row.MediaType)
		} else {
			response.SetHeader("Content-Disposition", filename.Disposition("attachment", row.Name))
			response.SetHeader("Content-Type", binaryType)
		}
		response.SetStatus(http.StatusOK)
		if err := deadline.Send(response.Context(), response, content, row.SizeBytes, sendingPatience); err != nil {
			s.logger.Debug("an attachment was not sent to its end", "attachment", id, "error", err)
		}
	}}, nil
}

func isPicture(mediaType string) bool {
	return measuredPictures[mediaType] != nil
}

func isShowable(mediaType string, content io.ReaderAt) bool {
	measured, err := measuredPictures[mediaType](io.NewSectionReader(content, 0, attachmentLimit))
	return err == nil && min(measured.Width, measured.Height) > 0 && max(measured.Width, measured.Height) <= longestSide
}

func mediaTypeOf(content *os.File) (string, error) {
	start := make([]byte, lookedAt)
	count, err := content.ReadAt(start, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("look at the start of an attachment: %w", err)
	}
	detected, _, _ := strings.Cut(http.DetectContentType(start[:count]), ";")
	switch {
	case isPicture(detected):
		if isShowable(detected, content) {
			return detected, nil
		}
		return binaryType, nil
	case detected == portableType:
		return portableType, nil
	case strings.HasPrefix(detected, "text/") && !bytes.ContainsRune(start[:count], 0):
		return plainType, nil
	default:
		return binaryType, nil
	}
}
