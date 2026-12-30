package install

import (
	"fmt"
	"io"

	"github.com/xicko/tsynapse/server/internal/wording"
)

type reporter func(said wording.Text)

func (c Computer) reporterTo(output io.Writer) reporter {
	return func(said wording.Text) {
		_, _ = fmt.Fprintln(output, "tsynapse: "+said.In(c.speaks))
	}
}

func inside(text wording.Text) wording.Text {
	return wording.Join([]wording.Text{wording.AsIs("  - "), text}, "")
}

type spokenError struct {
	error
	speaks wording.Language
}

func (e spokenError) Error() string {
	return wording.Known(e.error.Error()).In(e.speaks)
}

func (e spokenError) Unwrap() error {
	return e.error
}

func (c Computer) inOwnLanguage(err error) error {
	if err == nil {
		return nil
	}
	return spokenError{error: err, speaks: c.speaks}
}
