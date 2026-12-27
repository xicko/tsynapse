package files

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
)

var (
	errNoFile        = huma.Error404NotFound("there is no such file")
	errNoGroup       = huma.Error404NotFound("there is no such group of files")
	errNoUpload      = huma.Error404NotFound("there is no such upload")
	errComplete      = huma.Error409Conflict("the upload is complete, delete the file instead")
	errReused        = huma.Error409Conflict("this Idempotency-Key belongs to another upload")
	errGroupReused   = huma.Error409Conflict("this key belongs to another group of files")
	errGroupFull     = huma.Error409Conflict("this group has all of its files already")
	errGroupDeleted  = huma.Error410Gone("this group of files was deleted")
	errBusy          = huma.Error409Conflict("another chunk of this upload is still arriving")
	errWrongOffset   = huma.Error409Conflict("the upload continues at another offset")
	errTooLong       = huma.NewError(http.StatusRequestEntityTooLarge, "the chunk is longer than the upload or the chunk limit allows")
	errWrongType     = huma.Error415UnsupportedMediaType(fmt.Sprintf("a chunk is sent as %s", chunkType))
	errNoThumbnail   = huma.Error404NotFound("there is no thumbnail of this file")
	errNotSender     = huma.Error403Forbidden("only the device that sent the file can add its thumbnail")
	errNoView        = huma.Error415UnsupportedMediaType("there is no view of this kind of file, download it instead")
	errMismatch      = huma.Error422UnprocessableEntity("the content does not match its SHA-256, so the upload was discarded")
	errNoRoom        = huma.NewError(http.StatusInsufficientStorage, "there is not enough free space on the hub")
	errAway          = huma.Error503ServiceUnavailable("the hub's files directory is not available")
	errOvertaken     = huma.Error409Conflict("this chunk went silent, and the upload continues without it")
	errStalled       = huma.NewError(http.StatusRequestTimeout, "the chunk stopped arriving")
	errCutShort      = huma.Error400BadRequest("the chunk ended early")
	errStopping      = huma.Error503ServiceUnavailable("the hub is stopping, resume the upload when it is back")
	errUnknown       = huma.Error401Unauthorized("the caller is unknown")
	errNotForCaller  = huma.Error403Forbidden("only the device that the file is for can say whether it has it")
	errNoOffer       = huma.Error404NotFound("there is no such offer")
	errNotStraight   = core.Problem(http.StatusConflict, "files:not-straight", "this device does not fetch files straight from the sender")
	errOnHub         = core.Problem(http.StatusConflict, "files:on-hub", "the hub has this file already")
	errNoAddressHere = huma.Error503ServiceUnavailable("the calling device has no address on the tailnet")
	errNoAddress     = huma.Error503ServiceUnavailable("the computer has no address on the tailnet")
	errNoLength      = huma.NewError(http.StatusLengthRequired, "say how long the content is")
	errNoContent     = huma.Error422UnprocessableEntity("the content is empty")
	errTooLarge      = huma.NewError(http.StatusRequestEntityTooLarge, "the content is larger than allowed")
	errNoCopy        = huma.Error404NotFound("this is no longer on the hub")
)

func atOffset(problem error, offset int64) error {
	return huma.ErrorWithHeaders(problem, http.Header{"Upload-Offset": {strconv.FormatInt(offset, 10)}})
}

func isProblem(err error) bool {
	_, found := errors.AsType[huma.StatusError](err)
	return found
}

func explain(ctx context.Context, err error) error {
	if isProblem(err) {
		return err
	}
	if cause := interruptedBy(ctx); cause != nil {
		return cause
	}
	return err
}

func interruptedBy(ctx context.Context) error {
	cause := context.Cause(ctx)
	if errors.Is(cause, errNoUpload) || errors.Is(cause, errStopping) || errors.Is(cause, errOvertaken) {
		return cause
	}
	return nil
}

func interruption(ctx context.Context, received error) error {
	if cause := interruptedBy(ctx); cause != nil {
		return cause
	}
	if errors.Is(received, os.ErrDeadlineExceeded) {
		return errStalled
	}
	return errCutShort
}

func invalid(location, message string, value any) error {
	return huma.Error422UnprocessableEntity("validation failed", &huma.ErrorDetail{
		Location: location,
		Message:  message,
		Value:    value,
	})
}
