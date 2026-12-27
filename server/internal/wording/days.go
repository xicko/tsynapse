package wording

import "time"

var days = [len(tags)]string{English: "2 Jan", Mongolian: "1-р сарын 2"}

func OnDay(at time.Time, clock string) Text {
	var said Text
	for spoken, day := range days {
		said.in[spoken] = at.Format(day + " " + clock)
	}
	return said
}
