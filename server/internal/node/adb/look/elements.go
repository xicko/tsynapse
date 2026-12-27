package look

import (
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mostElements = 150
	labelLimit   = 120
	nameLimit    = 60
	kindLimit    = 24
)

type found struct {
	screen   area
	elements []nodelink.PhoneElement
	leftOut  int
}

func (f *found) walk(on node, isPart bool) {
	place, isOnScreen := on.area()
	if isOnScreen {
		place, isOnScreen = place.within(f.screen)
	}
	isShown := on.Visible && isOnScreen
	switch {
	case isShown && on.Scrollable && !on.Editable:
		f.add(on, place, on.ownLabel())
	case isShown && on.isPressed() && !f.isBackground(on, place):
		f.add(on, place, on.label())
		isPart = true
	case isShown && !isPart && on.ownLabel() != "":
		f.add(on, place, on.ownLabel())
	}
	for _, child := range on.Children {
		f.walk(child, isPart)
	}
}

func (f *found) isBackground(on node, place area) bool {
	return on.ownLabel() == "" && !on.Editable && len(on.Children) > 0 && place.size() > f.screen.size()/2
}

func (f *found) add(on node, place area, label string) {
	if len(f.elements) >= mostElements {
		f.leftOut++
		return
	}
	element := nodelink.PhoneElement{
		Kind: on.kind(), Label: label, Name: on.name(), States: on.states(),
		Left: place.left, Top: place.top, Right: place.right, Bottom: place.bottom,
	}
	switch {
	case on.Password:
	case on.Editable && !on.HintShowing:
		element.Value = shorten.Line(on.Text, labelLimit)
	case !on.Editable:
		element.Value = shorten.Line(on.State, labelLimit)
	}
	f.elements = append(f.elements, element)
}

func (n *node) isPressed() bool {
	return n.Clickable || n.LongClicks || n.Editable || n.Checked != nil
}

func (n *node) ownLabel() string {
	if n.Editable {
		label := n.Description
		if label == "" {
			label = n.Hint
		}
		if label == "" && n.HintShowing {
			label = n.Text
		}
		return shorten.Line(label, labelLimit)
	}
	if n.Description != "" {
		return shorten.Line(n.Description, labelLimit)
	}
	return shorten.Line(n.Text, labelLimit)
}

func (n *node) label() string {
	if own := n.ownLabel(); own != "" || n.Editable {
		return own
	}
	var parts []string
	n.gather(&parts)
	return shorten.Line(strings.Join(parts, ", "), labelLimit)
}

func (n *node) gather(parts *[]string) {
	for _, child := range n.Children {
		if child.isPressed() || child.Scrollable {
			continue
		}
		if own := child.ownLabel(); own != "" && child.Visible {
			*parts = append(*parts, own)
			continue
		}
		child.gather(parts)
	}
}

func (n *node) kind() string {
	class := n.Class[strings.LastIndexByte(n.Class, '.')+1:]
	switch {
	case n.Editable:
		return "field"
	case n.Role != "":
		return strings.ToLower(shorten.Line(n.Role, kindLimit))
	case strings.HasSuffix(class, "Switch"), strings.HasSuffix(class, "SwitchCompat"), strings.HasSuffix(class, "ToggleButton"):
		return "switch"
	case strings.HasSuffix(class, "RadioButton"):
		return "radio"
	case n.Checked != nil:
		return "checkbox"
	case strings.HasSuffix(class, "SeekBar"):
		return "slider"
	case strings.HasSuffix(class, "Spinner"):
		return "choice"
	case strings.HasSuffix(class, "WebView"):
		return "web page"
	case strings.HasSuffix(class, "Button"):
		return "button"
	case n.Scrollable:
		return "list"
	case n.Heading:
		return "heading"
	case n.isPressed():
		return "item"
	case strings.HasSuffix(class, "ImageView"):
		return "image"
	default:
		return "text"
	}
}

func (n *node) name() string {
	name := n.ResourceID[strings.LastIndexByte(n.ResourceID, '/')+1:]
	name = strings.Map(func(character rune) rune {
		if character > ' ' && character < 0x7f {
			return character
		}
		return -1
	}, name)
	return name[:min(len(name), nameLimit)]
}

func (n *node) states() []string {
	var states []string
	for _, state := range []struct {
		holds bool
		word  string
	}{
		{!n.Enabled, "disabled"},
		{n.Selected, "selected"},
		{n.Checked != nil && *n.Checked, "on"},
		{n.Checked != nil && !*n.Checked, "off"},
		{n.Editable && n.Focused, "focused"},
		{n.Password, "password"},
		{n.Scrollable && n.GoesForward, "scrolls on"},
		{n.Scrollable && n.GoesBack, "scrolls back"},
	} {
		if state.holds {
			states = append(states, state.word)
		}
	}
	return states
}
