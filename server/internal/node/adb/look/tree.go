package look

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	applicationWindow = 1
	keyboardWindow    = 2
)

type hierarchy struct {
	Windows []node `xml:"node"`
}

type node struct {
	WindowType   int  `xml:"window-type,attr"`
	WindowLayer  int  `xml:"window-layer,attr"`
	WindowActive bool `xml:"window-active,attr"`

	Text        string `xml:"text,attr"`
	Hint        string `xml:"hint,attr"`
	HintShowing bool   `xml:"hint-showing,attr"`
	Description string `xml:"content-desc,attr"`
	State       string `xml:"state-description,attr"`
	Role        string `xml:"role-description,attr"`
	Class       string `xml:"class,attr"`
	Package     string `xml:"package,attr"`
	ResourceID  string `xml:"resource-id,attr"`
	Bounds      string `xml:"bounds,attr"`

	Visible     bool  `xml:"visible-to-user,attr"`
	Clickable   bool  `xml:"clickable,attr"`
	LongClicks  bool  `xml:"long-clickable,attr"`
	Editable    bool  `xml:"editable,attr"`
	Enabled     bool  `xml:"enabled,attr"`
	Focused     bool  `xml:"focused,attr"`
	Selected    bool  `xml:"selected,attr"`
	Checkable   bool  `xml:"checkable,attr"`
	Checked     *bool `xml:"checked,attr"`
	Password    bool  `xml:"password,attr"`
	Heading     bool  `xml:"heading,attr"`
	Scrollable  bool  `xml:"scrollable,attr"`
	GoesForward bool  `xml:"can-scroll-forward,attr"`
	GoesBack    bool  `xml:"can-scroll-backward,attr"`

	Children []node `xml:"node"`
}

func parse(tree []byte) ([]node, error) {
	var read hierarchy
	if err := xml.Unmarshal([]byte(strings.Map(inXML, strings.ToValidUTF8(string(tree), string(utf8.RuneError)))), &read); err != nil {
		return nil, fmt.Errorf("read the elements on the screen: %w", err)
	}
	return read.Windows, nil
}

func inXML(character rune) rune {
	if character < ' ' && !strings.ContainsRune("\t\n\r", character) || character == '\uFFFE' || character == '\uFFFF' {
		return -1
	}
	return character
}

func inFront(windows []node) (shown []node, keyboard bool) {
	keyboard = slices.ContainsFunc(windows, func(window node) bool { return window.WindowType == keyboardWindow })
	front := slices.IndexFunc(windows, func(window node) bool { return window.WindowActive && window.WindowType != keyboardWindow })
	for index, window := range windows {
		isApp := window.WindowType == applicationWindow || window.WindowType == 0
		if index == front || isApp && (front < 0 || window.WindowLayer >= windows[front].WindowLayer) {
			shown = append(shown, window)
		}
	}
	slices.SortStableFunc(shown, func(a, b node) int { return cmp.Compare(b.WindowLayer, a.WindowLayer) })
	return shown, keyboard
}

type area struct {
	left   int
	top    int
	right  int
	bottom int
}

func (n *node) area() (area, bool) {
	var read area
	count, err := fmt.Sscanf(n.Bounds, "[%d,%d][%d,%d]", &read.left, &read.top, &read.right, &read.bottom)
	return read, err == nil && count == 4 && read.right > read.left && read.bottom > read.top
}

func (a area) size() int {
	return (a.right - a.left) * (a.bottom - a.top)
}

func (a area) within(screen area) (area, bool) {
	cut := area{left: max(a.left, screen.left), top: max(a.top, screen.top), right: min(a.right, screen.right), bottom: min(a.bottom, screen.bottom)}
	return cut, cut.right > cut.left && cut.bottom > cut.top
}

func oneLine(text string, limit int) string {
	printable := strings.Map(func(character rune) rune {
		if unicode.IsSpace(character) {
			return ' '
		}
		if !unicode.IsPrint(character) {
			return -1
		}
		return character
	}, text)
	characters := []rune(strings.Join(strings.Fields(printable), " "))
	if len(characters) <= limit {
		return string(characters)
	}
	return string(characters[:limit-1]) + "…"
}
