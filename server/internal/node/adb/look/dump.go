package look

import (
	"bytes"
	"errors"
	"math"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const DumpCommand = "uiautomator dump /dev/tty"

var (
	dumpStart = []byte("<hierarchy")
	dumpEnd   = []byte("</hierarchy>")

	errNoDump = errors.New("the phone sent no list of what is on its screen")
)

func AddDumped(to *nodelink.ADBLook, output []byte) error {
	start, end := bytes.Index(output, dumpStart), bytes.LastIndex(output, dumpEnd)
	if start < 0 || end < start {
		return errNoDump
	}
	windows, err := parse(output[start : end+len(dumpEnd)])
	if err != nil {
		return err
	}
	for index := range windows {
		windows[index].complete(area{left: math.MinInt32, top: math.MinInt32, right: math.MaxInt32, bottom: math.MaxInt32})
	}
	addWindows(to, windows)
	return nil
}

func (n *node) complete(shown area) {
	place, isPlaced := n.area()
	if isPlaced {
		place, n.Visible = place.within(shown)
	}
	if n.Scrollable && n.Visible {
		shown = place
	}
	n.Editable = strings.HasSuffix(n.Class, "EditText")
	if !n.Checkable {
		n.Checked = nil
	}
	for index := range n.Children {
		n.Children[index].complete(shown)
	}
}
