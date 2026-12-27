package testphones

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	elementPrefix = "e"

	errUnseen         = core.AgentRefusalError("Look at the phone first, with look_at_phone.")
	errUnknownElement = core.AgentRefusalError("The last answer has no element with this name. Look at the phone again.")
	errNoPlace        = core.AgentRefusalError("Name an element of the last answer, or x and y in the last picture.")
	errOutside        = core.AgentRefusalError("This is outside of the last picture.")
)

type view struct {
	nodelink.ADBLook
}

type place struct {
	x int
	y int
}

type area struct {
	left   int
	top    int
	right  int
	bottom int
}

func (v *view) element(name string) (nodelink.PhoneElement, error) {
	number, err := strconv.Atoi(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(name)), elementPrefix))
	if err != nil || number < 1 || number > len(v.Elements) {
		return nodelink.PhoneElement{}, errUnknownElement
	}
	return v.Elements[number-1], nil
}

func (v *view) placeOf(element string, x, y *int) (place, error) {
	switch {
	case v == nil:
		return place{}, errUnseen
	case element != "":
		found, err := v.element(element)
		if err != nil {
			return place{}, err
		}
		middleX, middleY := found.Middle()
		return place{x: within(middleX, v.ScreenWidth), y: within(middleY, v.ScreenHeight)}, nil
	case x == nil || y == nil:
		return place{}, errNoPlace
	case *x < 0 || *y < 0 || *x >= v.Width || *y >= v.Height:
		return place{}, errOutside
	default:
		return place{x: *x * v.ScreenWidth / v.Width, y: *y * v.ScreenHeight / v.Height}, nil
	}
}

func (v *view) areaOf(element string) (area, error) {
	switch {
	case v == nil:
		return area{}, errUnseen
	case element == "":
		return area{right: v.ScreenWidth, bottom: v.ScreenHeight}, nil
	}
	found, err := v.element(element)
	if err != nil {
		return area{}, err
	}
	return area{
		left: within(found.Left, v.ScreenWidth), top: within(found.Top, v.ScreenHeight),
		right: within(found.Right, v.ScreenWidth), bottom: within(found.Bottom, v.ScreenHeight),
	}, nil
}

func within(position, length int) int {
	return min(max(position, 0), length-1)
}

func (v *view) words(phone string) string {
	words := fmt.Sprintf("This is the screen of %s. The picture has %d × %d pixels.", phone, v.Width, v.Height)
	if v.Keyboard {
		words += " The keyboard is open."
	}
	if v.WantsFile {
		words += " The app waits for a photo or a file, and the picker of Android is not in the picture. Answer it with pick_file."
	}
	if v.Permission != "" {
		words += " The app asks for a permission, and the question of Android is not in the picture. Answer it with answer_permission."
	}
	switch {
	case v.Unreadable:
		words += " The phone did not tell what is on it, so use x and y in the picture."
	case len(v.Elements) == 0:
		words += " No app names an element on it, so use x and y in the picture."
	}
	if v.LeftOut > 0 {
		words += fmt.Sprintf(" %d more elements are left out.", v.LeftOut)
	}
	return words
}

func (v *view) shown() string {
	lines := make([]string, 0, len(v.Elements)+2)
	if v.App != "" {
		lines = append(lines, "app "+v.App)
	}
	if v.Permission != "" {
		lines = append(lines, "asks for permission "+v.Permission)
	}
	for index, element := range v.Elements {
		lines = append(lines, v.line(index+1, element))
	}
	return strings.Join(lines, "\n")
}

func (v *view) line(number int, element nodelink.PhoneElement) string {
	var line strings.Builder
	fmt.Fprintf(&line, "%s%d [%s]", elementPrefix, number, element.Kind)
	if element.Label != "" {
		fmt.Fprintf(&line, " %q", element.Label)
	}
	if element.Value != "" {
		fmt.Fprintf(&line, " = %q", element.Value)
	}
	if element.Name != "" {
		line.WriteString(" #" + element.Name)
	}
	x, y := element.Middle()
	fmt.Fprintf(&line, " at %d,%d", within(x*v.Width/v.ScreenWidth, v.Width), within(y*v.Height/v.ScreenHeight, v.Height))
	if len(element.States) > 0 {
		line.WriteString(" (" + strings.Join(element.States, ", ") + ")")
	}
	return line.String()
}
