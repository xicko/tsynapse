package look

import (
	"bytes"
	"errors"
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
		windows[index].complete()
	}
	addWindows(to, windows)
	return nil
}

func (n *node) complete() {
	n.Visible = true
	n.Editable = strings.HasSuffix(n.Class, "EditText")
	if !n.Checkable {
		n.Checked = nil
	}
	for index := range n.Children {
		n.Children[index].complete()
	}
}
