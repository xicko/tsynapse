package send

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node"
)

const (
	chunkType     = "application/offset+octet-stream"
	largestAnswer = 16 << 20
	silence       = 30 * time.Second
)

var errImpostor = errors.New("something else answers at the address of that computer")

type refusal struct {
	status int
	detail string
}

func (r refusal) Error() string {
	if r.detail == "" {
		return "the answer was " + http.StatusText(r.status)
	}
	return r.detail
}

func isRefusal(err error, status int) bool {
	refused, found := errors.AsType[refusal](err)
	return found && refused.status == status
}

const beforeTheReason = "cannot take the file: "

func reasonNotToTake(err error) string {
	refused, _ := errors.AsType[refusal](err)
	_, reason, _ := strings.Cut(refused.detail, beforeTheReason)
	return reason
}

type upload struct {
	ID            uuid.UUID `json:"id"`
	SizeBytes     int64     `json:"sizeBytes"`
	ReceivedBytes int64     `json:"receivedBytes"`
	MaxChunkBytes int64     `json:"maxChunkBytes"`
}

func (u upload) isComplete() bool {
	return u.ReceivedBytes == u.SizeBytes
}

type peer struct {
	requests *node.HubRequests
	key      string
	proof    string
}

func (p peer) ask(ctx context.Context, method, path string, header http.Header, body, result any) error {
	ctx, cancel := context.WithTimeout(ctx, silence)
	defer cancel()
	call := node.Call{Method: method, Path: path, Header: header}
	if body != nil {
		content, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("write a request: %w", err)
		}
		if call.Header == nil {
			call.Header = http.Header{}
		}
		call.Header.Set("Content-Type", "application/json")
		call.Body, call.Length = bytes.NewReader(content), int64(len(content))
	}
	_, err := p.do(ctx, call, result)
	return err
}

func (p peer) upload(ctx context.Context, id uuid.UUID) (upload, error) {
	var found upload
	err := p.ask(ctx, http.MethodGet, "/uploads/"+id.String(), nil, nil, &found)
	return found, err
}

func (p peer) append(ctx context.Context, id uuid.UUID, offset int64, chunk io.Reader, length int64) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	alarm := time.AfterFunc(silence, cancel)
	defer alarm.Stop()
	header, err := p.do(ctx, node.Call{
		Method: http.MethodPatch,
		Path:   "/uploads/" + id.String(),
		Header: http.Header{"Content-Type": {chunkType}, "Upload-Offset": {strconv.FormatInt(offset, 10)}},
		Body:   movingReader{chunk, alarm},
		Length: length,
	}, nil)
	if err != nil {
		return err
	}
	if header.Get("Upload-Offset") != strconv.FormatInt(offset+length, 10) {
		return errors.New("the answer does not say that everything arrived")
	}
	return nil
}

func (p peer) do(ctx context.Context, call node.Call, result any) (_ http.Header, err error) {
	if p.key != "" {
		if call.Header == nil {
			call.Header = http.Header{}
		}
		call.Header.Set("Authorization", "Bearer "+p.key)
	}
	response, err := p.requests.Do(ctx, call)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if p.proof != "" && response.Header.Get("Upload-Receiver") != p.proof {
		return nil, errImpostor
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, largestAnswer))
	if err != nil {
		return nil, fmt.Errorf("read the answer: %w", err)
	}
	if response.StatusCode >= http.StatusMultipleChoices {
		return nil, refusal{status: response.StatusCode, detail: detailOf(content)}
	}
	if result != nil && json.Unmarshal(content, result) != nil {
		return nil, fmt.Errorf("the answer to %s cannot be read", call.Path)
	}
	return response.Header, nil
}

func detailOf(content []byte) string {
	var problem struct {
		Detail string `json:"detail"`
		Errors []struct {
			Location string `json:"location"`
			Message  string `json:"message"`
		} `json:"errors"`
	}
	if json.Unmarshal(content, &problem) != nil {
		return ""
	}
	var detail strings.Builder
	detail.WriteString(problem.Detail)
	for _, one := range problem.Errors {
		fmt.Fprintf(&detail, ". %s %s", strings.TrimPrefix(one.Location, "body."), one.Message)
	}
	return detail.String()
}

type movingReader struct {
	io.Reader
	alarm *time.Timer
}

func (r movingReader) Read(buffer []byte) (int, error) {
	r.alarm.Reset(silence)
	return r.Reader.Read(buffer)
}
