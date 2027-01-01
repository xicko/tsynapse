package camera

import (
	"errors"
	"fmt"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type ending struct {
	why   nodelink.CameraEnd
	cause error
}

func (e *ending) Error() string {
	if e.cause == nil {
		return string(e.why)
	}
	return fmt.Sprintf("%s: %v", e.why, e.cause)
}

func (e *ending) Unwrap() error {
	return e.cause
}

func endedAs(why nodelink.CameraEnd, cause error) error {
	return &ending{why: why, cause: cause}
}

func whyOf(err error) nodelink.CameraEnd {
	if known, isKnown := errors.AsType[*ending](err); isKnown {
		return known.why
	}
	return nodelink.CameraOther
}
