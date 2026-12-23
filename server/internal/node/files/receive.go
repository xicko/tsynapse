package files

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/httperror"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	uploadPath  = "/api/v1/uploads/{uploadId}"
	chunkType   = "application/offset+octet-stream"
	maxChunk    = 64 << 20
	restTimeout = 5 * time.Second
	bearer      = "Bearer "
)

var past = time.Unix(1, 0)

type receiver struct {
	reception *reception
	host      string
}

type progress struct {
	ID            string    `json:"id"`
	SizeBytes     int64     `json:"sizeBytes"`
	ReceivedBytes int64     `json:"receivedBytes"`
	MaxChunkBytes int64     `json:"maxChunkBytes"`
	ExpiresAt     time.Time `json:"expiresAt"`
}

type refusal struct {
	status int
	detail string
}

func (r receiver) routes() http.Handler {
	routes := http.NewServeMux()
	routes.HandleFunc("OPTIONS "+uploadPath, r.preflight)
	routes.HandleFunc("GET "+uploadPath, r.introduced(r.tell))
	routes.HandleFunc("PATCH "+uploadPath, r.introduced(r.append))
	routes.HandleFunc("DELETE "+uploadPath, r.introduced(r.cancel))
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		_ = http.NewResponseController(response).SetReadDeadline(time.Now().Add(r.reception.patience.body))
		if request.Host != r.host {
			refuse(response, refusal{http.StatusMisdirectedRequest, "this address is not the one that was introduced"})
			return
		}
		header := response.Header()
		header.Set("Access-Control-Allow-Origin", "*")
		header.Set("Access-Control-Expose-Headers", "Upload-Offset, Upload-Status, Upload-Receiver")
		header.Set("Cache-Control", "no-store")
		routes.ServeHTTP(response, request)
	})
}

func (r receiver) preflight(response http.ResponseWriter, _ *http.Request) {
	header := response.Header()
	header.Set("Access-Control-Allow-Methods", "GET, PATCH, DELETE")
	header.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Upload-Offset")
	header.Set("Access-Control-Max-Age", "600")
	response.WriteHeader(http.StatusNoContent)
}

func (r receiver) introduced(serve func(http.ResponseWriter, *http.Request, *arrival)) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		sender, err := r.reception.tailnet.Resolve(request.Context(), request.RemoteAddr)
		if errors.Is(err, identity.ErrUnknownPeer) {
			refuse(response, refusal{http.StatusForbidden, "this computer takes files only from the tailnet"})
			return
		}
		if err != nil {
			r.reception.logger.Error("recognize a sender", "error", err)
			refuse(response, refusal{http.StatusServiceUnavailable, "this computer cannot tell who is sending"})
			return
		}
		key, found := strings.CutPrefix(request.Header.Get("Authorization"), bearer)
		if !found {
			refuse(response, refusal{http.StatusNotFound, errNotExpected.Error()})
			return
		}
		expected, receiverKey, err := r.reception.enter(request.PathValue("uploadId"), sender.DeviceID, key)
		if err != nil {
			refuse(response, refusal{http.StatusNotFound, errNotExpected.Error()})
			return
		}
		defer r.reception.leave(expected)
		response.Header().Set("Upload-Receiver", receiverKey)
		serve(response, request, expected)
	}
}

func (r receiver) tell(response http.ResponseWriter, _ *http.Request, expected *arrival) {
	response.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(response).Encode(progress{
		ID:            expected.id,
		SizeBytes:     expected.expected.SizeBytes,
		ReceivedBytes: expected.received.Load(),
		MaxChunkBytes: maxChunk,
		ExpiresAt:     r.reception.expiryOf(expected),
	})
}

func (r receiver) append(response http.ResponseWriter, request *http.Request, expected *arrival) {
	offset, problem := readChunkHeaders(request)
	if problem != nil {
		refuse(response, *problem)
		return
	}
	turn, release, err := expected.take(request.Context())
	if err != nil {
		refuseAt(response, expected, refusal{http.StatusConflict, "a newer chunk took over"})
		return
	}
	defer release()
	switch {
	case offset != expected.received.Load():
		refuseAt(response, expected, refusal{http.StatusConflict, errElsewhere.Error()})
	case request.ContentLength > expected.remaining():
		refuseAt(response, expected, refusal{http.StatusRequestEntityTooLarge, "the chunk is longer than the file"})
	default:
		r.store(turn, response, request, expected)
	}
}

func readChunkHeaders(request *http.Request) (int64, *refusal) {
	offset, err := strconv.ParseInt(request.Header.Get("Upload-Offset"), 10, 64)
	if err != nil || offset < 0 {
		return 0, &refusal{http.StatusUnprocessableEntity, "Upload-Offset must be the bytes received so far"}
	}
	if mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type")); err != nil || mediaType != chunkType {
		return 0, &refusal{http.StatusUnsupportedMediaType, "a chunk is sent as " + chunkType}
	}
	switch {
	case request.ContentLength < 0:
		return 0, &refusal{http.StatusLengthRequired, "a chunk needs a Content-Length"}
	case request.ContentLength > maxChunk:
		return 0, &refusal{http.StatusRequestEntityTooLarge, "the chunk is too long"}
	default:
		return offset, nil
	}
}

func (r receiver) store(turn context.Context, response http.ResponseWriter, request *http.Request, expected *arrival) {
	if !expected.finished.Load() {
		content, stop := guarded(turn, http.NewResponseController(response), request, r.reception.patience.silent)
		err := r.reception.receive(turn, expected, content)
		stop()
		if err != nil {
			r.report(response, expected, err)
			return
		}
	}
	state := "incomplete"
	if expected.finished.Load() {
		state = "complete"
	}
	response.Header().Set("Upload-Status", state)
	response.Header().Set("Upload-Offset", strconv.FormatInt(expected.received.Load(), 10))
	response.WriteHeader(http.StatusNoContent)
}

func (r receiver) report(response http.ResponseWriter, expected *arrival, err error) {
	if errors.Is(err, errElsewhere) {
		refuseAt(response, expected, refusal{http.StatusConflict, err.Error()})
		return
	}
	if !isRefused(err) {
		refuseAt(response, expected, refusal{http.StatusBadRequest, "the chunk ended early"})
		return
	}
	r.reception.logger.Warn("a file could not be stored", "way", "direct", "reason", err)
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, errDamaged):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, errNoRoom):
		status = http.StatusInsufficientStorage
	}
	refuse(response, refusal{status, "the computer did not keep the file: " + describe(err)})
}

func (r receiver) cancel(response http.ResponseWriter, _ *http.Request, expected *arrival) {
	if !r.reception.cancel(expected) {
		refuse(response, refusal{http.StatusConflict, "the file has already arrived"})
		return
	}
	response.WriteHeader(http.StatusNoContent)
}

func refuseAt(response http.ResponseWriter, expected *arrival, reason refusal) {
	response.Header().Set("Upload-Offset", strconv.FormatInt(expected.received.Load(), 10))
	refuse(response, reason)
}

func refuse(response http.ResponseWriter, reason refusal) {
	_ = http.NewResponseController(response).SetReadDeadline(time.Now().Add(restTimeout))
	response.Header().Set("Connection", "close")
	httperror.Write(response, reason.status, reason.detail)
}

type impatientReader struct {
	ctx         context.Context
	body        io.Reader
	silent      time.Duration
	setDeadline func(time.Time) error
}

func guarded(ctx context.Context, controller *http.ResponseController, request *http.Request, silent time.Duration) (io.Reader, func()) {
	reader := impatientReader{
		ctx:         ctx,
		body:        io.LimitReader(request.Body, request.ContentLength),
		silent:      silent,
		setDeadline: controller.SetReadDeadline,
	}
	interrupted := make(chan struct{})
	release := context.AfterFunc(ctx, func() {
		defer close(interrupted)
		_ = controller.SetReadDeadline(past)
	})
	return reader, func() {
		if release() {
			_ = controller.SetReadDeadline(time.Time{})
			return
		}
		<-interrupted
	}
}

func (r impatientReader) Read(target []byte) (int, error) {
	_ = r.setDeadline(time.Now().Add(r.silent))
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.body.Read(target)
}
