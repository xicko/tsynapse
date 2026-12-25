package send

import (
	"errors"
	"io/fs"
)

func ReasonOf(err error) string {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "it is no longer there"
	case errors.Is(err, fs.ErrPermission):
		return "the computer may not read it"
	case errors.Is(err, ErrChanged):
		return "it changed while it was sent"
	case errors.Is(err, ErrFolder):
		return "it is a folder"
	case errors.Is(err, ErrNotNormal):
		return "it is not a normal file"
	case errors.Is(err, ErrBadName):
		return "its name is too long or not plain text"
	}
	if broken, found := errors.AsType[*fs.PathError](err); found {
		return "the computer cannot read it: " + broken.Err.Error()
	}
	if refused, found := errors.AsType[refusal](err); found {
		return refused.Error()
	}
	return "the connection did not hold"
}
